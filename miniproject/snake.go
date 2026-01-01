package miniproject

import (
	"log"
	"math/rand"
	"time"

	"github.com/nsf/termbox-go"
)

type point struct {
	x, y int
}

var (
	snake     []point
	direction = point{1, 0}
	food      point
	width     = 30
	height    = 20
	score     = 0
	gameover  = false
)

func placeFood() {
	food = point{
		x: rand.Intn(width),
		y: rand.Intn(height),
	}
}

func Resetgame() {
	snake = []point{{width / 2, height / 2}}
	placeFood()
	score = 0
	gameover = false
	direction = point{1, 0}
}
func HandleInput() {
	for {
		switch ev := termbox.PollEvent(); ev.Type {
		case termbox.EventKey:
			switch ev.Key {
			case termbox.KeyArrowUp:
				if direction.y != 1 {
					direction = point{0, -1}
				}
			case termbox.KeyArrowDown:
				if direction.y != -1 {
					direction = point{0, 1}
				}
			case termbox.KeyArrowLeft:
				if direction.x != 1 {
					direction = point{-1, 0}
				}
			case termbox.KeyArrowRight:
				if direction.x != -1 {
					direction = point{1, 0}
				}
			}
		}
	}
}
func update() {
	head := snake[0]
	newHead := point{head.x + direction.x, head.y + direction.y}

	// collision with walls
	if newHead.x < 0 || newHead.x >= width || newHead.y < 0 || newHead.y >= height {
		gameover = true
		return
	}
	// collision with body
	for _, p := range snake {
		if p == newHead {
			gameover = true
			return
		}
	}
	// Eat Food
	if newHead == food {
		score++
		placeFood()
	} else {
		snake = snake[:len(snake)-1] //remove tail
	}
	snake = append([]point{newHead}, snake...) //add new head
}

func Draw() {
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)

	// draw snake
	for _, p := range snake {
		termbox.SetCell(p.x, p.y, '█', termbox.ColorWhite, termbox.ColorDefault)
	}
	// Draw food
	termbox.SetCell(food.x, food.y, '●', termbox.ColorRed, termbox.ColorDefault)

	termbox.Flush()

}
func PrintstringCentered(x, y int, format string) {
	Out := []rune(format)
	for i, r := range Out {
		termbox.SetCell(x+i, y, r, termbox.ColorWhite, termbox.ColorDefault)
	}
}

func Snake() {
	err := termbox.Init()
	if err != nil {
		log.Fatal(err)
	}
	defer termbox.Close()

	rand.Seed(time.Now().UnixNano())
	Resetgame()

	go HandleInput()

	for !gameover {
		update()
		Draw()
		time.Sleep(200 * time.Millisecond)
	}

	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)
	msg := "Game over!  score: %d | press esc to Exit"
	PrintstringCentered(width/2, height/2, msg)
	termbox.Flush()

	// Wait for EScto exit
	for {
		switch ev := termbox.PollEvent(); ev.Type {
		case termbox.EventKey:
			if ev.Key == termbox.KeyEsc {
				return
			}
		}
	}
}
