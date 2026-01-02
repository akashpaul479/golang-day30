package miniproject

import (
	"log"
	"math/rand"
	"time"

	"github.com/nsf/termbox-go"
)

type point struct {
	X, Y int
}

var (
	Snake     []point
	direction = point{1, 0}
	Food      point
	Width     = 30
	Height    = 20
	Score     = 0
	Gameover  = false
)

func PlaceFood() {
	Food = point{
		X: rand.Intn(Width),
		Y: rand.Intn(Height),
	}
}

func Resetgame() {
	Snake = []point{{Width / 2, Height / 2}}
	PlaceFood()
	Score = 0
	Gameover = false
	direction = point{1, 0}
}
func HandleInput() {
	for {
		switch ev := termbox.PollEvent(); ev.Type {
		case termbox.EventKey:
			switch ev.Key {
			case termbox.KeyArrowUp:
				if direction.Y != 1 {
					direction = point{0, -1}
				}
			case termbox.KeyArrowDown:
				if direction.Y != -1 {
					direction = point{0, 1}
				}
			case termbox.KeyArrowLeft:
				if direction.X != 1 {
					direction = point{-1, 0}
				}
			case termbox.KeyArrowRight:
				if direction.X != -1 {
					direction = point{1, 0}
				}
			}
		}
	}
}
func update() {
	head := Snake[0]
	newHead := point{head.X + direction.X, head.Y + direction.Y}

	// collision with walls
	if newHead.X < 0 || newHead.X >= Width || newHead.Y < 0 || newHead.Y >= Height {
		Gameover = true
		return
	}
	// collision with body
	for _, p := range Snake {
		if p == newHead {
			Gameover = true
			return
		}
	}
	// Eat Food
	if newHead == Food {
		Score++
		PlaceFood()
	} else {
		Snake = Snake[:len(Snake)-1] //remove tail
	}
	Snake = append([]point{newHead}, Snake...) //add new head
}

func Draw() {
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)

	// draw snake
	for _, p := range Snake {
		termbox.SetCell(p.X, p.Y, '█', termbox.ColorWhite, termbox.ColorDefault)
	}
	// Draw food
	termbox.SetCell(Food.X, Food.Y, '●', termbox.ColorRed, termbox.ColorDefault)

	termbox.Flush()

}
func PrintstringCentered(x, y int, format string) {
	Out := []rune(format)
	for i, r := range Out {
		termbox.SetCell(x+i, y, r, termbox.ColorWhite, termbox.ColorDefault)
	}
}

func Snakes() {
	err := termbox.Init()
	if err != nil {
		log.Fatal(err)
	}
	defer termbox.Close()

	rand.Seed(time.Now().UnixNano())
	Resetgame()

	go HandleInput()

	for !Gameover {
		update()
		Draw()
		time.Sleep(200 * time.Millisecond)
	}

	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)
	msg := "Game over!  score: %d | press esc to Exit"
	PrintstringCentered(Width/2, Height/2, msg)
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
