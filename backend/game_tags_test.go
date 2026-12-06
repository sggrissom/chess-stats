package backend

import "testing"

func hasTag(tags []string, target string) bool {
	for _, t := range tags {
		if t == target {
			return true
		}
	}
	return false
}

func TestTagGameCleanConvertedWin(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{0.2, 0.4, 1, 2, 3.2, 3.4, 3.5, 3.7, 3.6, 3.8}
	m := []int{1, 1, 2, 2, 3, 3, 4, 4, 5, 5}
	res := TagGameFromSeries("white", e, m, thr)
	if !hasTag(res.Tags, "ConvertedWin") || !hasTag(res.Tags, "WhiteHadWin") {
		t.Fatalf("expected converted sustained win tags: %+v", res.Tags)
	}
}

func TestTagGameMissedWinThrow(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{-3.2, -3.3, -3.5, -3.6, -3.8, -3.9, 0.1, 0.2}
	m := []int{1, 1, 2, 2, 3, 3, 4, 4}
	res := TagGameFromSeries("white", e, m, thr)
	if !hasTag(res.Tags, "Throw") || !hasTag(res.Tags, "MissedWin") {
		t.Fatalf("expected throw and missed win tags: %+v", res.Tags)
	}
}

func TestTagGameSavedGame(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{0.1, 3.2, 3.4, 3.5, 3.6, 3.7, 3.9, 0.0}
	m := []int{1, 1, 2, 2, 3, 3, 4, 4}
	res := TagGameFromSeries("draw", e, m, thr)
	if !hasTag(res.Tags, "SavedGame") {
		t.Fatalf("expected saved game tag: %+v", res.Tags)
	}
}

func TestTagGameChaoticBothWinning(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{3.1, 3.2, 3.4, 3.6, 3.7, 3.8, -3.2, -3.3, -3.4, -3.5, -3.6, -3.7}
	m := []int{1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6}
	res := TagGameFromSeries("black", e, m, thr)
	if !hasTag(res.Tags, "ChaoticGame") {
		t.Fatalf("expected chaotic game tag: %+v", res.Tags)
	}
}

func TestTagGameSingleSwing(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{0.1, 0.3, 0.4, -3.2, -3.3}
	m := []int{1, 1, 2, 2, 3}
	res := TagGameFromSeries("black", e, m, thr)
	if !hasTag(res.Tags, "SingleSwingGame") {
		t.Fatalf("expected single swing tag: %+v", res.Tags)
	}
}

func TestTagGameGradualOutplay(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{0.0, -0.2, -0.5, -0.8, -1.1, -1.3, -1.6}
	m := []int{1, 1, 2, 2, 3, 3, 4, 4}
	res := TagGameFromSeries("black", e, m, thr)
	if !hasTag(res.Tags, "GradualOutplay") {
		t.Fatalf("expected gradual outplay tag: %+v", res.Tags)
	}
}

func TestTagGameOpeningTags(t *testing.T) {
	thr := DefaultGameTagThresholds()
	resW := TagGameFromSeries("white", []float64{0.1, 2.2}, []int{1, 10}, thr)
	resB := TagGameFromSeries("black", []float64{0.1, -2.2}, []int{1, 10}, thr)
	resN := TagGameFromSeries("draw", []float64{0.1, 0.4}, []int{1, 10}, thr)
	if !hasTag(resW.Tags, "WhiteWonOpening") || !hasTag(resB.Tags, "BlackWonOpening") || !hasTag(resN.Tags, "OpeningNeutral") {
		t.Fatalf("opening tags missing: W=%+v B=%+v N=%+v", resW.Tags, resB.Tags, resN.Tags)
	}
}

func TestTagGameMateAndPracticalSpike(t *testing.T) {
	thr := DefaultGameTagThresholds()
	fromMoves := []MoveAnalysis{{MoveNumber: 1, Evaluation: 20}, {MoveNumber: 2, IsMate: true, MateIn: 3}}
	resMate := TagGameFromEvals("white", fromMoves, thr)
	resTac := TagGameFromSeries("white", []float64{0.1, 5.1, 0.0}, []int{1, 2, 2}, thr)
	if !hasTag(resMate.Tags, "WhiteHadWin") || !hasTag(resTac.Tags, "WhiteHadWin") {
		t.Fatalf("expected practical win via mate/spike: mate=%+v tac=%+v", resMate.Tags, resTac.Tags)
	}
}

func TestTagGameBriefThreeNotSustained(t *testing.T) {
	thr := DefaultGameTagThresholds()
	res := TagGameFromSeries("white", []float64{0.1, 3.1, 0.2, 0.3}, []int{1, 2, 2, 3}, thr)
	if hasTag(res.Tags, "WhiteHadWin") {
		t.Fatalf("should not be practical win: %+v", res.Tags)
	}
}

func TestTagGameNoComebackFromSmallLead(t *testing.T) {
	thr := DefaultGameTagThresholds()
	e := []float64{0.4, 0.2, -0.3, 0.1, 0.2}
	m := []int{1, 1, 2, 2, 3}
	res := TagGameFromSeries("white", e, m, thr)
	if hasTag(res.Tags, "ComebackWin") || hasTag(res.Tags, "BackAndForthGame") {
		t.Fatalf("should not tag small-advantage game as comeback/back-and-forth: %+v", res.Tags)
	}
}

func TestRecordTaggedPositionResultTracksTwoBinaryPositionRecords(t *testing.T) {
	var records TaggedRecords
	recordTaggedPositionResult(&records, "win", true, false)
	recordTaggedPositionResult(&records, "loss", false, true)
	recordTaggedPositionResult(&records, "draw", false, false)

	if records.AnalyzedGames != 3 {
		t.Fatalf("expected every analyzed game to be counted, got %d", records.AnalyzedGames)
	}
	if records.HadWinningPosition.Yes != 1 || records.HadWinningPosition.No != 2 {
		t.Fatalf("expected a binary user winning-position split without result buckets: %+v", records)
	}
	if records.OpponentNeverHadWinningPosition.Yes != 2 || records.OpponentNeverHadWinningPosition.No != 1 {
		t.Fatalf("expected a binary opponent-never-had-winning-position split without result buckets: %+v", records)
	}
}

func TestClassifyGameStories(t *testing.T) {
	thr := DefaultGameTagThresholds()
	failed := TagGameFromSeries("black", []float64{3.2, 3.4, 3.5, 3.7, 3.8, 3.9, 0, -4}, nil, thr)
	story := classifyGame("loss", "white", false, nil, failed)
	if story.Category != "failed_conversion" {
		t.Fatalf("expected credit for a failed conversion, got %+v", story)
	}

	timeWin := TagGameFromSeries("white", []float64{-4, -4.2, -4.1, -4.3, -4.4, -4.5}, nil, thr)
	story = classifyGame("win", "white", true, nil, timeWin)
	if story.Category != "time_win" {
		t.Fatalf("expected a time swindle, got %+v", story)
	}
}

func TestClassifyEarlyCheckmate(t *testing.T) {
	evals := []MoveAnalysis{{MoveNumber: 12, IsMate: true, MateIn: 2}}
	tagged := TagGameFromEvals("white", evals, DefaultGameTagThresholds())
	story := classifyGame("win", "white", false, evals, tagged)
	if story.Category != "early_checkmate" {
		t.Fatalf("expected an early checkmate story, got %+v", story)
	}
}

func TestGamePerformanceRewardsSustainedPlayOverSuddenMate(t *testing.T) {
	quickMate := make([]MoveAnalysis, 20)
	quickMate[19] = MoveAnalysis{MoveNumber: 10, Color: "black", IsMate: true, MateIn: -1}
	sustainedWin := make([]MoveAnalysis, 50)
	for i := 12; i < len(sustainedWin); i++ {
		sustainedWin[i].Evaluation = -125
		if i >= 42 {
			sustainedWin[i].Evaluation = -400
		}
	}
	quick := scoreGamePerformance("win", "black", false, 99, quickMate)
	sustained := scoreGamePerformance("win", "black", false, 80, sustainedWin)
	if quick >= 65 || sustained <= 75 || sustained <= quick {
		t.Fatalf("expected strongest score for sustained play, got quick mate=%d sustained=%d", quick, sustained)
	}
}

func TestGamePerformanceUsesBoardForTimeouts(t *testing.T) {
	moves := make([]MoveAnalysis, 24)
	for i := range moves {
		moves[i].Evaluation = -400
	}
	for _, tc := range []struct {
		color, result, category string
	}{
		{"black", "loss", "time_loss"},
		{"white", "win", "time_win"},
	} {
		game := Game{Result: tc.result, UserColor: tc.color, EndReason: "timeout"}
		analysis := &GameAnalysis{Moves: moves}
		tags := TagGameFromEvals(gameOutcomeForUserGame(game), moves, DefaultGameTagThresholds())
		story := buildGameStory(game, analysis, tags)
		boardResult := "loss"
		if tc.color == "black" {
			boardResult = "win"
		}
		want := scoreGamePerformance(boardResult, tc.color, false, 0, moves)
		if story.Category != tc.category || story.Score != want {
			t.Errorf("%s %s: got %+v, want %s with on-board score %d", tc.color, tc.result, story, tc.category, want)
		}
	}
}

func TestGamePerformanceCreditsWinningChancesInLoss(t *testing.T) {
	outplayed := make([]MoveAnalysis, 24)
	missedWin := make([]MoveAnalysis, 24)
	for i := range outplayed {
		outplayed[i].Evaluation = -400
		missedWin[i].Evaluation = -400
		if i < 16 {
			missedWin[i].Evaluation = 400
		}
	}
	converted := scoreGamePerformance("loss", "white", false, 0, outplayed)
	missed := scoreGamePerformance("loss", "white", false, 0, missedWin)
	if missed <= converted {
		t.Fatalf("expected credit for reaching a winning position, got missed=%d outplayed=%d", missed, converted)
	}
}

func TestGamePerformanceRewardsUserAccuracyAndCapsBrilliants(t *testing.T) {
	moves := make([]MoveAnalysis, 40)
	base := scoreGamePerformance("draw", "white", false, 75, moves)
	accurate := scoreGamePerformance("draw", "white", false, 100, moves)
	if accurate <= base {
		t.Fatalf("expected higher accuracy to improve the score, got %d vs %d", accurate, base)
	}
	for i := range moves[:3] {
		moves[i].Color = "white"
		moves[i].Brilliant = true
	}
	if white := scoreGamePerformance("draw", "white", false, 75, moves); white != base+4 {
		t.Errorf("expected a capped bonus for user brilliants, got %d", white)
	}
	if black := scoreGamePerformance("draw", "black", false, 75, moves); black != base {
		t.Errorf("expected no bonus for the opponent’s brilliants, got %d", black)
	}
}

func TestGameToRecentItemIncludesDerivedStoryForCompletedAnalysis(t *testing.T) {
	game := Game{Id: "game-1", Result: "win", UserColor: "white"}
	analysis := GameAnalysis{
		Status:        AnalysisStatusDone,
		WhiteAccuracy: 92,
		BlackAccuracy: 85,
		Moves: []MoveAnalysis{
			{MoveNumber: 1, Color: "white", Evaluation: 25},
			{MoveNumber: 2, Color: "black", Evaluation: 40},
		},
	}

	item := gameToRecentItem(game, OpeningInfo{}, &analysis)
	if item.Story == nil {
		t.Fatal("expected completed analysis to expose the derived game story")
	}
	if item.Story.Score < 0 || item.Story.Score > 100 {
		t.Fatalf("expected score in the display range, got %d", item.Story.Score)
	}
}

func TestGameToRecentItemOmitsStoryWithoutAnalysis(t *testing.T) {
	item := gameToRecentItem(Game{Id: "game-1", Result: "win", UserColor: "white"}, OpeningInfo{}, nil)
	if item.Story != nil {
		t.Fatalf("expected no derived story without analysis, got %+v", item.Story)
	}
	if item.AnalysisStatus != AnalysisStatusNone {
		t.Fatalf("expected absent analysis status, got %d", item.AnalysisStatus)
	}
}
