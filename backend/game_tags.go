package backend

import (
	"math"
	"sort"
	"strings"
)

const mateEval = 100.0

type GameTag string

const (
	TagWhiteHadWin GameTag = "WhiteHadWin"
	TagBlackHadWin GameTag = "BlackHadWin"
	TagChaoticGame GameTag = "ChaoticGame"

	TagConvertedWin GameTag = "ConvertedWin"
	TagMissedWin    GameTag = "MissedWin"
	TagSavedGame    GameTag = "SavedGame"
	TagComebackWin  GameTag = "ComebackWin"
	TagThrow        GameTag = "Throw"

	TagStableGame        GameTag = "StableGame"
	TagSingleSwingGame   GameTag = "SingleSwingGame"
	TagMultipleSwingGame GameTag = "MultipleSwingGame"
	TagDecidedBySwing    GameTag = "DecidedBySwing"
	TagGradualOutplay    GameTag = "GradualOutplay"
	TagBackAndForthGame  GameTag = "BackAndForthGame"

	TagWhiteWonOpening GameTag = "WhiteWonOpening"
	TagBlackWonOpening GameTag = "BlackWonOpening"
	TagOpeningNeutral  GameTag = "OpeningNeutral"
	TagEarlySwing      GameTag = "EarlySwing"
	TagLateSwing       GameTag = "LateSwing"
	TagEndgameDecision GameTag = "EndgameDecision"
)

type GameTagThresholds struct {
	PracticalWinningEval  float64
	PracticalWinningPlies int
	ImmediateWinningEval  float64
	OpeningEvalThreshold  float64
	OpeningMoveNumber     int
	MajorSwingThreshold   float64
	StableSwingThreshold  float64
	LateMoveNumber        int
}

func DefaultGameTagThresholds() GameTagThresholds {
	return GameTagThresholds{3, 6, 5, 2, 10, 3, 2, 30}
}

type GameTagMetrics struct {
	LastWhiteEval        float64
	MaxWhiteEval         float64
	MaxBlackEval         float64
	LargestSwing         float64
	MajorSwingCount      int
	FirstWhiteWinningPly int
	FirstBlackWinningPly int
	OpeningEval          float64
}

type GameTagResult struct {
	Tags    []string
	Metrics GameTagMetrics
}

// GameStory tells how the game ended and scores the user’s on-board performance.
type GameStory struct {
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Score       int    `json:"score"`
}

func buildGameStory(game Game, analysis *GameAnalysis, tagged GameTagResult) GameStory {
	timedOut := strings.Contains(strings.ToLower(game.EndReason), "time")
	story := classifyGame(game.Result, game.UserColor, timedOut, analysis.Moves, tagged)
	accuracy := analysis.WhiteAccuracy
	if game.UserColor == "black" {
		accuracy = analysis.BlackAccuracy
	}
	story.Score = scoreGamePerformance(game.Result, game.UserColor, timedOut, accuracy, analysis.Moves)
	return story
}

func classifyGame(result, userColor string, timedOut bool, evals []MoveAnalysis, tagged GameTagResult) GameStory {
	userHadWin := hasGameTag(tagged.Tags, string(TagWhiteHadWin))
	opponentHadWin := hasGameTag(tagged.Tags, string(TagBlackHadWin))
	userWonOpening := hasGameTag(tagged.Tags, string(TagWhiteWonOpening))
	opponentWonOpening := hasGameTag(tagged.Tags, string(TagBlackWonOpening))
	if userColor == "black" {
		userHadWin, opponentHadWin = opponentHadWin, userHadWin
		userWonOpening, opponentWonOpening = opponentWonOpening, userWonOpening
	}
	if timedOut && (result == "win" || result == "loss") {
		final := tagged.Metrics.LastWhiteEval
		if userColor == "black" {
			final = -final
		}
		threshold := DefaultGameTagThresholds().PracticalWinningEval
		position := "competitive"
		if final >= threshold {
			position = "winning"
		} else if final <= -threshold {
			position = "losing"
		}
		if result == "loss" {
			return GameStory{Category: "time_loss", Title: "Lost on time", Description: "Your clock expired. Your last analyzed position was " + position + "."}
		}
		return GameStory{Category: "time_win", Title: "Won on time", Description: "Your opponent's clock expired. Your last analyzed position was " + position + "."}
	}
	earlyMate := false
	for _, move := range evals {
		if move.IsMate && move.MoveNumber <= 20 && ((userColor == "white" && move.MateIn > 0) || (userColor == "black" && move.MateIn < 0)) {
			earlyMate = true
			break
		}
	}

	if result == "win" {
		switch {
		case earlyMate:
			return GameStory{Category: "early_checkmate", Title: "Early checkmate", Description: "You had a forced mate within the first 20 moves."}
		case hasGameTag(tagged.Tags, string(TagGradualOutplay)):
			return GameStory{Category: "slow_outplay", Title: "Slow outplay", Description: "No single blunder decided it; your advantage grew steadily."}
		case userWonOpening:
			return GameStory{Category: "opening_win", Title: "Opening win", Description: "You earned a decisive advantage in the opening and brought it home."}
		case opponentHadWin:
			return GameStory{Category: "comeback_win", Title: "Comeback win", Description: "Your opponent had a winning position, but you fought back."}
		case hasGameTag(tagged.Tags, string(TagDecidedBySwing)):
			return GameStory{Category: "tactical_win", Title: "Tactical breakthrough", Description: "One major middle-game swing decided the result."}
		default:
			return GameStory{Category: "converted_win", Title: "Clean conversion", Description: "You reached a winning position and converted it."}
		}
	}
	if result == "loss" {
		switch {
		case userHadWin:
			return GameStory{Category: "failed_conversion", Title: "Failed conversion", Description: "You did the hard part and reached a winning position, but did not convert it."}
		case opponentWonOpening:
			return GameStory{Category: "opening_loss", Title: "Opening loss", Description: "The decisive disadvantage began in the opening."}
		case hasGameTag(tagged.Tags, string(TagDecidedBySwing)):
			return GameStory{Category: "tactical_loss", Title: "Tactical blunder", Description: "One major evaluation swing decided the game."}
		case hasGameTag(tagged.Tags, string(TagGradualOutplay)):
			return GameStory{Category: "slow_outplay", Title: "Slow outplay", Description: "The position slipped away gradually without one decisive blunder."}
		default:
			return GameStory{Category: "loss", Title: "Decisive loss", Description: "Your opponent built and converted the better position."}
		}
	}
	if opponentHadWin {
		return GameStory{Category: "saved_draw", Title: "Saved game", Description: "You held a draw after your opponent reached a winning position."}
	}
	if userHadWin {
		return GameStory{Category: "missed_win", Title: "Missed win", Description: "You reached a winning position before the game ended in a draw."}
	}
	return GameStory{Category: "balanced_draw", Title: "Balanced draw", Description: "Neither player established a sustained winning advantage."}
}

// scoreGamePerformance centers an even game at 50. Positions are graded on a
// shared scale so one forced mate cannot outweigh sustained play.
func scoreGamePerformance(result, userColor string, timedOut bool, accuracy float64, moves []MoveAnalysis) int {
	const closingPlies = 8
	winningEval := DefaultGameTagThresholds().PracticalWinningEval
	closingStart := max(0, len(moves)-closingPlies)
	var total, closing, last float64
	brilliantMoves := 0
	for i, move := range moves {
		eval := normalizeEval(move)
		if userColor == "black" {
			eval = -eval
		}
		last = max(-1, min(1, eval/winningEval))
		total += last
		if i >= closingStart {
			closing += last
		}
		if move.Color == userColor && move.Brilliant {
			brilliantMoves++
		}
	}

	// Average the finish over four moves each so games ending abruptly get
	// modest credit for a single swing. A flag uses the last analyzed position
	// for that component and takes its result credit from the board as well.
	closing /= float64(max(1, len(moves)-closingStart))
	var outcome float64
	switch {
	case timedOut && (result == "win" || result == "loss"):
		closing = last
		outcome = last
	case result == "win":
		outcome = 1
	case result == "loss":
		outcome = -1
	}

	score := 50 + 24*total/float64(max(1, len(moves))) + 20*closing + 4*outcome
	if accuracy > 0 && accuracy <= 100 {
		reliability := min(1, float64(len(moves))/40)
		score += max(-3, min(3, (accuracy-75)*0.12)) * reliability
	}
	score += float64(min(brilliantMoves, 2) * 2)
	return max(0, min(100, int(math.Round(score))))
}

func TagGameFromEvals(result string, evals []MoveAnalysis, thresholds GameTagThresholds) GameTagResult {
	vals := make([]float64, 0, len(evals))
	moves := make([]int, 0, len(evals))
	for _, e := range evals {
		vals = append(vals, normalizeEval(e))
		moves = append(moves, e.MoveNumber)
	}
	return TagGameFromSeries(result, vals, moves, thresholds)
}

// Record the start of the earliest qualifying run, including a run that
// first qualified via a spike and subsequently met the duration threshold.
type winningRun struct {
	length, firstPly int
}

func (run *winningRun) observe(eval float64, ply int, t GameTagThresholds) {
	if eval < t.PracticalWinningEval {
		run.length = 0
		return
	}
	run.length++
	start := ply
	if run.length == t.PracticalWinningPlies {
		start = ply - run.length + 1
	} else if eval < t.ImmediateWinningEval {
		return
	}
	if run.firstPly == 0 || start < run.firstPly {
		run.firstPly = start
	}
}

func TagGameFromSeries(result string, whiteEvals []float64, moveNumbers []int, t GameTagThresholds) GameTagResult {
	if len(whiteEvals) == 0 {
		return GameTagResult{Tags: []string{string(TagOpeningNeutral)}}
	}
	if len(moveNumbers) != len(whiteEvals) {
		moveNumbers = make([]int, len(whiteEvals))
		for i := range whiteEvals {
			moveNumbers[i] = (i / 2) + 1
		}
	}
	m := GameTagMetrics{MaxBlackEval: math.MaxFloat64 * -1}
	tags := map[GameTag]bool{}
	var whiteRun, blackRun winningRun
	crosses := 0
	zone := 0
	largestSwingAfter := 0.0
	largestSwingIdx := -1
	earlyBlunder := false
	lateBlunder := false

	for i, v := range whiteEvals {
		if v > m.MaxWhiteEval {
			m.MaxWhiteEval = v
		}
		if -v > m.MaxBlackEval {
			m.MaxBlackEval = -v
		}
		whiteRun.observe(v, i+1, t)
		blackRun.observe(-v, i+1, t)

		z := 0
		if v >= t.StableSwingThreshold {
			z = 1
		}
		if v <= -t.StableSwingThreshold {
			z = -1
		}
		if zone != 0 && z != 0 && z != zone {
			crosses++
		}
		if z != 0 {
			zone = z
		}

		if i > 0 {
			sw := math.Abs(v - whiteEvals[i-1])
			if sw >= t.MajorSwingThreshold {
				m.MajorSwingCount++
				if moveNumbers[i] <= t.OpeningMoveNumber {
					earlyBlunder = true
				}
				if moveNumbers[i] >= t.LateMoveNumber {
					lateBlunder = true
				}
				if sw > m.LargestSwing {
					m.LargestSwing = sw
					largestSwingAfter = v
					largestSwingIdx = i
				}
			}
		}
	}

	m.FirstWhiteWinningPly = whiteRun.firstPly
	m.FirstBlackWinningPly = blackRun.firstPly
	whiteHadWin := whiteRun.firstPly > 0
	blackHadWin := blackRun.firstPly > 0
	firstSustainMove := 0
	for _, ply := range []int{whiteRun.firstPly, blackRun.firstPly} {
		if ply > 0 && (firstSustainMove == 0 || moveNumbers[ply-1] < firstSustainMove) {
			firstSustainMove = moveNumbers[ply-1]
		}
	}

	if whiteHadWin {
		tags[TagWhiteHadWin] = true
	}
	if blackHadWin {
		tags[TagBlackHadWin] = true
	}
	if whiteHadWin && blackHadWin {
		tags[TagChaoticGame] = true
	}

	finalEval := whiteEvals[len(whiteEvals)-1]
	m.LastWhiteEval = finalEval
	whiteLosingAtSomePoint := blackHadWin
	blackLosingAtSomePoint := whiteHadWin
	switch result {
	case "white":
		if whiteHadWin {
			tags[TagConvertedWin] = true
		}
		if blackHadWin {
			tags[TagMissedWin], tags[TagThrow] = true, true
		}
		if whiteLosingAtSomePoint {
			tags[TagComebackWin] = true
		}
	case "black":
		if blackHadWin {
			tags[TagConvertedWin] = true
		}
		if whiteHadWin {
			tags[TagMissedWin], tags[TagThrow] = true, true
		}
		if blackLosingAtSomePoint {
			tags[TagComebackWin] = true
		}
	case "draw":
		if whiteHadWin || blackHadWin {
			tags[TagSavedGame] = true
		}
		if whiteHadWin {
			tags[TagMissedWin] = true
		}
		if blackHadWin {
			tags[TagMissedWin] = true
		}
	}

	if m.MajorSwingCount == 1 {
		tags[TagSingleSwingGame] = true
	}
	if m.MajorSwingCount >= 2 {
		tags[TagMultipleSwingGame] = true
	}
	if m.MajorSwingCount == 0 && !whiteHadWin && !blackHadWin {
		tags[TagStableGame] = true
	}
	if crosses > 1 {
		tags[TagBackAndForthGame] = true
	}
	if earlyBlunder {
		tags[TagEarlySwing] = true
	}
	if lateBlunder {
		tags[TagLateSwing] = true
	}

	if largestSwingIdx >= 0 {
		if (result == "white" && largestSwingAfter > 0) || (result == "black" && largestSwingAfter < 0) {
			tags[TagDecidedBySwing] = true
		}
	}

	if result == "white" && finalEval > 0 && m.MajorSwingCount == 0 {
		tags[TagGradualOutplay] = true
	}
	if result == "black" && finalEval < 0 && m.MajorSwingCount == 0 {
		tags[TagGradualOutplay] = true
	}

	m.OpeningEval = whiteEvals[len(whiteEvals)-1]
	for i := range whiteEvals {
		if moveNumbers[i] >= t.OpeningMoveNumber {
			m.OpeningEval = whiteEvals[i]
			break
		}
	}
	if m.OpeningEval >= t.OpeningEvalThreshold {
		tags[TagWhiteWonOpening] = true
	} else if m.OpeningEval <= -t.OpeningEvalThreshold {
		tags[TagBlackWonOpening] = true
	} else {
		tags[TagOpeningNeutral] = true
	}

	if (largestSwingIdx >= 0 && moveNumbers[largestSwingIdx] >= t.LateMoveNumber) || (firstSustainMove >= t.LateMoveNumber && firstSustainMove > 0) {
		tags[TagEndgameDecision] = true
	}

	out := make([]string, 0, len(tags))
	for k := range tags {
		out = append(out, string(k))
	}
	sort.Strings(out)
	return GameTagResult{Tags: out, Metrics: m}
}

func normalizeEval(ma MoveAnalysis) float64 {
	if ma.IsMate {
		if ma.MateIn > 0 {
			return mateEval
		}
		if ma.MateIn < 0 {
			return -mateEval
		}
	}
	return float64(ma.Evaluation) / 100.0
}
