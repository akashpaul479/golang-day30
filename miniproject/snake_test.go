package miniproject_test

import (
	"games/miniproject"
	"testing"
)

func TestResetgame(t *testing.T) {
	tests := []struct {
		name string // description of this test case
	}{
		{name: "reset snake state"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			miniproject.Resetgame()

			if len(miniproject.Snake) != 1 {
				t.Errorf("Expected snake length 1 , got %d", len(miniproject.Snake))

				if miniproject.Score != 0 {
					t.Errorf("Expected score 0 , got %d", miniproject.Score)
				}
				if miniproject.Gameover {
					t.Errorf("Gameover should false after reset!")
				}
			}
		})
	}
}

func TestPlaceFood(t *testing.T) {
	tests := []struct {
		name string // description of this test case
	}{
		{name: "Food should be inside bound"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			miniproject.Resetgame()
			miniproject.PlaceFood()

			if miniproject.Food.X < 0 || miniproject.Food.X >= miniproject.Width || miniproject.Food.Y < 0 || miniproject.Food.Y >= miniproject.Height {
				t.Errorf("food out of bounds: (%d,%d)", miniproject.Food.X, miniproject.Food.Y)
			}

		})
	}
}
