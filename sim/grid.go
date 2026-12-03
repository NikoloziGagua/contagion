// The grid: a quick way to find the ill people near someone without
// checking the whole population.

package sim

import "math"

// Grid sorts the infected agents into square cells at least Radius
// wide. An infected agent within Radius of a healthy one is then in the
// healthy agent's cell or a neighbouring cell, so each healthy agent
// only checks 9 cells instead of the whole population.
//
// Only infected agents go in, because they are the only ones a healthy
// agent needs to find. The infected agents in cell c are
// order[start[c]:start[c+1]].
type Grid struct {
	cols   int     // cells across (and down) the world
	scale  float64 // cols / world size: turns a position into a column
	start  []int32 // where each cell's agents begin in order
	count  []int32 // infected agents per cell, while building
	cursor []int32 // next free place per cell, while building
	cell   []int32 // the cell each infected agent is in
	order  []int32 // infected agent numbers, sorted by cell
}

// newGrid makes an empty grid for these settings.
//
// Cells are at least Radius wide, and wide enough that there are no
// more cells than agents, which keeps memory and clearing time in line
// with the population.
func newGrid(s *Settings) *Grid {
	size := math.Max(s.Radius, s.WorldSize/math.Sqrt(float64(s.Agents)))

	cols := int(s.WorldSize / size)
	if cols < 1 {
		cols = 1
	}

	cells := cols * cols

	return &Grid{
		cols:   cols,
		scale:  float64(cols) / s.WorldSize,
		start:  make([]int32, cells+1),
		count:  make([]int32, cells),
		cursor: make([]int32, cells),
		cell:   make([]int32, s.Agents),
		order:  make([]int32, s.Agents),
	}
}

// cellOf returns the cell that position (x, y) falls in. Cells are
// numbered row by row: cell = row * cols + column.
func (g *Grid) cellOf(x, y float64) int {
	// min keeps someone standing exactly on the far edge in the last cell
	cx := min(int(x*g.scale), g.cols-1)
	cy := min(int(y*g.scale), g.cols-1)

	return cy*g.cols + cx
}

// build sorts the infected agents into cells on one goroutine (a
// counting sort): count them in each cell, work out where each cell
// starts, then place each one. Who is infected comes from cur, the
// start of the step; where they are comes from next, after the move.
func (g *Grid) build(cur, next []Agent) {
	// the lists are reused every step, and count is the only one built
	// up with ++, so it has to start from zero
	clear(g.count)

	// pass 1: count the infected agents in each cell, and remember
	// which cell each one is in for pass 3
	for i := range next {
		if cur[i].Status == Infected {
			c := g.cellOf(next[i].X, next[i].Y)
			g.cell[i] = int32(c)
			g.count[c]++
		}
	}

	// pass 2: a running total says where each cell's agents begin in
	// order. The extra last entry marks where the last cell ends.
	var total int32

	for c := range g.count {
		g.start[c] = total
		g.cursor[c] = total
		total += g.count[c]
	}

	g.start[len(g.count)] = total

	// pass 3: put each infected agent in the next free place of its
	// cell, then move that cell's cursor on by one
	for i := range next {
		if cur[i].Status == Infected {
			c := g.cell[i]
			g.order[g.cursor[c]] = int32(i)
			g.cursor[c]++
		}
	}
}

// infectedNear counts the agents within the radius of agent i that
// were infected at the start of the step, using positions after this
// step's move.
func (g *Grid) infectedNear(next []Agent, i int, r2 float64) int {
	x, y := next[i].X, next[i].Y
	c := g.cellOf(x, y)
	cx, cy := c%g.cols, c/g.cols

	near := 0

	// this cell and the 8 around it; max and min stop at the edge of
	// the world, so a corner cell only checks 4
	for ny := max(cy-1, 0); ny <= min(cy+1, g.cols-1); ny++ {
		for nx := max(cx-1, 0); nx <= min(cx+1, g.cols-1); nx++ {
			c := ny*g.cols + nx

			// the infected agents in cell c (none if the cell is empty)
			for _, j := range g.order[g.start[c]:g.start[c+1]] {
				dx := next[j].X - x
				dy := next[j].Y - y

				// compare squared distances, so no square root is needed
				if dx*dx+dy*dy < r2 {
					near++
				}
			}
		}
	}

	return near
}

// infectedNearAll does the same as infectedNear by checking every agent.
// It is slow, but simple enough to trust, so tests use it to check the
// grid.
func infectedNearAll(cur, next []Agent, i int, r2 float64) int {
	x, y := next[i].X, next[i].Y
	near := 0

	for j := range cur {
		if cur[j].Status != Infected {
			continue
		}

		dx := next[j].X - x
		dy := next[j].Y - y

		if dx*dx+dy*dy < r2 {
			near++
		}
	}

	return near
}
