package backend

import "sort"

type PositionHistory struct {
	FirstLosingMove int  `json:"firstLosingMove"`
	Recovered       bool `json:"recovered"`
}

// Stockfish evaluates before each played move. A change seen before White's
// turn belongs to Black's preceding move, including across a move-number boundary.
func positionHistory(color string, moves []MoveAnalysis, m GameTagMetrics) PositionHistory {
	ply := m.FirstBlackWinningPly
	if color == "black" {
		ply = m.FirstWhiteWinningPly
	}
	if ply < 2 {
		return PositionHistory{}
	}
	history := PositionHistory{FirstLosingMove: moves[ply-2].MoveNumber}
	for _, move := range moves[ply:] {
		value := normalizeEval(move)
		if color == "black" {
			value = -value
		}
		if value >= -1 {
			history.Recovered = true
			break
		}
	}
	return history
}

type positionSample struct {
	id                        string
	start                     int64
	completedMoves, firstLoss int
	lost                      bool
}

type CheckpointWindow struct {
	EndTime int64                  `json:"endTime"`
	Games   int                    `json:"games"`
	Records []BinaryPositionRecord `json:"records"`
}

type PositionTrend struct {
	TimeControl           string             `json:"timeControl"`
	Windows               []CheckpointWindow `json:"windows"`
	LossesWithPosition    int                `json:"lossesWithPosition"`
	LossesWithoutPosition int                `json:"lossesWithoutPosition"`
	MedianFirstLoss       float64            `json:"medianFirstLoss"`
}

func positionTrend(control string, games []positionSample) PositionTrend {
	sort.Slice(games, func(i, j int) bool {
		if games[i].start == games[j].start {
			return games[i].id < games[j].id
		}
		return games[i].start < games[j].start
	})
	trend := PositionTrend{TimeControl: control}
	var losses []int
	for i, game := range games {
		if game.lost {
			if game.firstLoss > 0 {
				losses = append(losses, game.firstLoss)
			} else {
				trend.LossesWithoutPosition++
			}
		}
		end := i + 1
		if end != len(games) && (end < 50 || end%10 != 0) {
			continue
		}
		window := CheckpointWindow{EndTime: game.start, Games: min(end, 50), Records: make([]BinaryPositionRecord, 3)}
		for _, sample := range games[end-window.Games : end] {
			for j, move := range []int{10, 20, 30} {
				failed := sample.firstLoss > 0 && sample.firstLoss <= move
				if failed || sample.completedMoves >= move {
					updateBinaryPositionRecord(&window.Records[j], !failed)
				}
			}
		}
		trend.Windows = append(trend.Windows, window)
	}
	sort.Ints(losses)
	if n := len(losses); n > 0 {
		trend.LossesWithPosition = n
		trend.MedianFirstLoss = float64(losses[(n-1)/2]+losses[n/2]) / 2
	}
	return trend
}
