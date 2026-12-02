package highscores

import "slices"


type HighScores struct{
	scores []int;
}

// NewHighScores returns a new HighScores object.
func NewHighScores(scores []int) *HighScores {
	highscore := new(HighScores);
	
	highscore.scores = scores
	return highscore
}

// Scores returns all the scores.
func (s *HighScores) Scores() []int {
	return s.scores
}

// Latest returns the latest (last) score.
func (s *HighScores) Latest() int {
	return s.scores[len(s.scores) - 1]
}

// PersonalBest returns the best (highest) score.
func (s *HighScores) PersonalBest() int {
	return s.TopThree()[0]
}

// TopThree returns the top three scores.
func (s *HighScores) TopThree() []int {
	sorted_scores := slices.Clone(s.scores)
	slices.Sort(sorted_scores)
	slices.Reverse(sorted_scores)
	
	n := min(3, len(sorted_scores))

	return sorted_scores[:n]
}
