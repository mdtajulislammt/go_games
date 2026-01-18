package game

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
)

const leaderboardFile = "leaderboard.csv"

type Score struct {
	Name     string
	Score    int
	Time     float64
	Level    string
}

func SaveScore(name string, score int, timeSec float64, level string) {
	file, _ := os.OpenFile(leaderboardFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	_ = writer.Write([]string{name, strconv.Itoa(score), fmt.Sprintf("%.2f", timeSec), level})
}

func PrintLeaderboard() {
	file, err := os.Open(leaderboardFile)
	if err != nil {
		fmt.Println("No leaderboard found!")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, _ := reader.ReadAll()

	var scores []Score
	for _, r := range records {
		sc, _ := strconv.Atoi(r[1])
		tm, _ := strconv.ParseFloat(r[2], 64)
		scores = append(scores, Score{Name: r[0], Score: sc, Time: tm, Level: r[3]})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	fmt.Println("\n🏆 Leaderboard")
	fmt.Println("Name | Score | Time | Level")
	for _, s := range scores {
		fmt.Printf("%s | %d | %.2f sec | %s\n", s.Name, s.Score, s.Time, s.Level)
	}
}
