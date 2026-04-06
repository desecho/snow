package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

var snowChars = []string{"❄", "❅", "❆", "*", "·", "•", ".", "∗"}

type Snowflake struct {
	x     float64
	y     float64
	speed float64
	drift float64
	char  string
}

func newSnowflake(width int) Snowflake {
	return Snowflake{
		x:     float64(rand.Intn(width)),
		y:     0,
		speed: 0.3 + rand.Float64()*0.7,
		drift: (rand.Float64() - 0.5) * 0.3,
		char:  snowChars[rand.Intn(len(snowChars))],
	}
}

func main() {
	// Put terminal in raw mode
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set raw mode: %v\n", err)
		os.Exit(1)
	}
	cleanup := func() {
		term.Restore(int(os.Stdin.Fd()), oldState)
		// Restore the main screen buffer instead of clearing the user's terminal.
		fmt.Print("\033[0m\033[?25h\033[?1049l")
	}
	defer cleanup()

	// Handle signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Handle keyboard input
	keyCh := make(chan byte, 10)
	go func() {
		buf := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil || n == 0 {
				return
			}
			keyCh <- buf[0]
		}
	}()

	// Draw in the alternate screen buffer so exiting restores the previous terminal contents.
	fmt.Print("\033[?1049h\033[?25l\033[2J\033[H")

	width, height, _ := term.GetSize(int(os.Stdout.Fd()))

	var flakes []Snowflake

	wind := 0.0
	windTimer := 0

	ticker := time.NewTicker(33 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-sigCh:
			return
		case key := <-keyCh:
			if key == 27 || key == 3 { // Esc or Ctrl+C
				return
			}
		case <-ticker.C:
		}

		// Check for terminal resize
		newW, newH, _ := term.GetSize(int(os.Stdout.Fd()))
		if newW != width || newH != height {
			width, height = newW, newH
			fmt.Print("\033[2J")
		}

		if width == 0 || height == 0 {
			continue
		}

		// Update wind
		windTimer--
		if windTimer <= 0 {
			wind = (rand.Float64() - 0.5) * 0.6
			windTimer = 30 + rand.Intn(90)
		}

		// Spawn new snowflakes
		spawnRate := width / 12
		if spawnRate < 1 {
			spawnRate = 1
		}
		for i := 0; i < rand.Intn(spawnRate+1); i++ {
			flakes = append(flakes, newSnowflake(width))
		}

		// Build a screen buffer
		buf := make([][]string, height)
		for i := range buf {
			buf[i] = make([]string, width)
			for j := range buf[i] {
				buf[i][j] = " "
			}
		}

		// Update and draw snowflakes
		alive := flakes[:0]
		for i := range flakes {
			f := &flakes[i]
			f.y += f.speed
			f.x += f.drift + wind

			ix := int(f.x)
			iy := int(f.y)

			// Wrap horizontally
			if ix < 0 {
				ix += width
				f.x += float64(width)
			} else if ix >= width {
				ix -= width
				f.x -= float64(width)
			}

			// Drop flakes that fall off the bottom
			if iy >= height {
				continue
			}

			if iy >= 0 && ix >= 0 && ix < width {
				buf[iy][ix] = f.char
			}

			alive = append(alive, *f)
		}
		flakes = alive

		// Render
		var sb strings.Builder
		sb.WriteString("\033[H") // Move cursor to top-left
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sb.WriteString(buf[y][x])
			}
			if y < height-1 {
				sb.WriteString("\r\n")
			}
		}
		fmt.Print(sb.String())
	}
}
