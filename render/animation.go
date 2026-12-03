// Package render turns simulation results into pictures: an animated
// GIF of the agents and an SVG chart of the totals over time.
package render

import (
	"image"
	"image/color"
	"image/gif"
	"os"

	"contagion/sim"
)

// colours used in every picture
var (
	background = color.RGBA{255, 255, 255, 255}
	healthy    = color.RGBA{55, 138, 221, 255}
	ill        = color.RGBA{226, 75, 74, 255}
	immune     = color.RGBA{170, 169, 164, 255}
)

// palette indexes for the GIF
const (
	paintBackground uint8 = iota
	paintHealthy
	paintIll
	paintImmune
)

var palette = color.Palette{background, healthy, ill, immune}

// barHeight is the strip under each frame showing the share of
// healthy, infected and recovered agents.
const barHeight = 12

// Animation collects frames while a simulation runs and saves them as
// an animated GIF.
type Animation struct {
	size   int     // frame width and height in pixels
	world  float64 // world size, to scale positions to pixels
	every  int     // keep one frame every this many steps
	frames []*image.Paletted
	delays []int
}

// NewAnimation returns an empty animation of size x size pixels that
// keeps one frame every `every` steps.
func NewAnimation(size int, world float64, every int) *Animation {
	return &Animation{size: size, world: world, every: max(every, 1)}
}

// Observe draws a frame. It matches sim.Observer, so it can be passed
// straight to a run.
func (a *Animation) Observe(step int, agents []sim.Agent) {
	// skip the steps between frames
	if step%a.every != 0 {
		return
	}

	// the picture of the world, plus the bar underneath
	img := image.NewPaletted(image.Rect(0, 0, a.size, a.size+barHeight), palette)

	// with lots of agents, big dots would cover the whole picture
	dot := 4
	if len(agents) > 5000 {
		dot = 1
	}

	// infected agents last, so they show on top
	for i := range agents {
		if agents[i].Status != sim.Infected {
			a.drawDot(img, agents[i], dot)
		}
	}

	for i := range agents {
		if agents[i].Status == sim.Infected {
			a.drawDot(img, agents[i], dot+1)
		}
	}

	a.drawBar(img, sim.CountAgents(agents), len(agents))

	// GIF delays are in hundredths of a second, so 4 = 0.04 s per frame
	a.frames = append(a.frames, img)
	a.delays = append(a.delays, 4)
}

// drawDot paints one agent as a square of side dot.
func (a *Animation) drawDot(img *image.Paletted, ag sim.Agent, dot int) {
	// world position to pixel, with the dot centred on the agent
	scale := float64(a.size) / a.world
	px := int(ag.X*scale) - dot/2
	py := int(ag.Y*scale) - dot/2

	paint := paintHealthy

	switch ag.Status {
	case sim.Infected:
		paint = paintIll
	case sim.Recovered:
		paint = paintImmune
	}

	// max and min stop a dot on the edge from going outside the picture
	for y := max(py, 0); y < min(py+dot, a.size); y++ {
		for x := max(px, 0); x < min(px+dot, a.size); x++ {
			img.SetColorIndex(x, y, paint)
		}
	}
}

// drawBar paints the strip under the frame: healthy, then infected,
// then recovered, each as wide as its share of the population.
func (a *Animation) drawBar(img *image.Paletted, c sim.Counts, total int) {
	// where the healthy part ends and where the infected part ends
	edgeS := c.S * a.size / total
	edgeI := (c.S + c.I) * a.size / total

	for y := a.size; y < a.size+barHeight; y++ {
		for x := 0; x < a.size; x++ {
			paint := paintImmune

			if x < edgeS {
				paint = paintHealthy
			} else if x < edgeI {
				paint = paintIll
			}

			img.SetColorIndex(x, y, paint)
		}
	}
}

// Save writes the animation to a GIF file. The last frame is held for
// two seconds before it loops.
func (a *Animation) Save(path string) error {
	if len(a.delays) > 0 {
		a.delays[len(a.delays)-1] = 200
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}

	err = gif.EncodeAll(f, &gif.GIF{Image: a.frames, Delay: a.delays})
	if err != nil {
		f.Close()

		return err
	}

	return f.Close()
}
