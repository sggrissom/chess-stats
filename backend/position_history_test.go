package backend

import "testing"

func TestPositionHistoryAttributesPreviousMove(t *testing.T) {
	for _, tc := range []struct {
		color string
		cp    []int
		want  PositionHistory
	}{
		{"white", []int{0, 0, -500, 0}, PositionHistory{1, true}},
		{"black", []int{0, 0, 0, 300, 510, 320, 330, 340, 350}, PositionHistory{2, false}},
		{"white", []int{0, -300, -320, -330, -340, -350, -360, -150}, PositionHistory{1, false}},
		{"black", []int{0, 300, 0}, PositionHistory{}},
	} {
		var moves []MoveAnalysis
		for i, cp := range tc.cp {
			moves = append(moves, MoveAnalysis{MoveNumber: i/2 + 1, Evaluation: cp})
		}
		tags := TagGameFromEvals("draw", moves, DefaultGameTagThresholds())
		if got := positionHistory(tc.color, moves, tags.Metrics); got != tc.want {
			t.Errorf("%v: got %+v want %+v", tc.cp, got, tc.want)
		}
	}
}

func TestPositionWindows(t *testing.T) {
	games := []positionSample{{start: 1, completedMoves: 9, firstLoss: 8, lost: true}, {start: 2, completedMoves: 12}, {start: 3, completedMoves: 40, lost: true}, {start: 4, completedMoves: 26, firstLoss: 20, lost: true}}
	got := positionTrend("600", games)
	if got.MedianFirstLoss != 14 || got.LossesWithoutPosition != 1 || got.LossesWithPosition != 2 {
		t.Fatal(got)
	}
	for i, want := range []BinaryPositionRecord{{Yes: 3, No: 1}, {Yes: 1, No: 2}, {Yes: 1, No: 2}} {
		if got.Windows[0].Records[i] != want {
			t.Fatal(got.Windows)
		}
	}
	for len(games) < 51 {
		games = append(games, positionSample{start: int64(len(games) + 1), completedMoves: 30})
	}
	got = positionTrend("600", games)
	if len(got.Windows) != 2 || got.Windows[1].Games != 50 || got.Windows[1].Records[0].No != 0 {
		t.Fatal(got.Windows)
	}
}

func TestTimeoutUsesLatestPosition(t *testing.T) {
	tags := TagGameFromSeries("white", []float64{-6, 0, 4}, nil, DefaultGameTagThresholds())
	story := ClassifyGame("loss", "black", "timeout", nil, tags)
	if story.Category != "time_loss" || story.Description != "Your clock expired. Your last analyzed position was losing." {
		t.Fatal(story)
	}
}
