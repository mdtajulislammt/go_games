package game

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func StartWeb() {
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")

	r.GET("/", showIndex)
	r.POST("/start", startGame)
	r.POST("/guess", makeGuess)
	r.GET("/result", showResult)
	r.GET("/leaderboard", showLeaderboard)
	r.Run(":8080")
}

func showIndex(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func startGame(c *gin.Context) {
	level := c.PostForm("level")

	var maxNum, attempts int

	switch level {
	case "easy":
		maxNum = 10
		attempts = 7
	case "medium":
		maxNum = 20
		attempts = 5
	case "hard":
		maxNum = 50
		attempts = 3
	default:
		maxNum = 20
		attempts = 5
	}

	secret := generateSecret(maxNum)

	// save in store
	Store = GameStore{
		Level:    level,
		MaxNum:   maxNum,
		Attempts: attempts,
		Secret:   secret,
	}

	c.HTML(http.StatusOK, "game.html", gin.H{
		"level":    level,
		"maxNum":   maxNum,
		"attempts": attempts,
		"message":  "",
	})
}

func makeGuess(c *gin.Context) {
	guessStr := c.PostForm("guess")
	guess, _ := strconv.Atoi(guessStr)

	Store.Attempts--

	hint := getHint(Store.Secret, guess)

	if guess == Store.Secret {
		Store.Win = true
		c.Redirect(http.StatusSeeOther, "/result")
		return
	}

	if Store.Attempts <= 0 {
		Store.Win = false
		c.Redirect(http.StatusSeeOther, "/result")
		return
	}

	c.HTML(http.StatusOK, "game.html", gin.H{
		"level":    Store.Level,
		"maxNum":   Store.MaxNum,
		"attempts": Store.Attempts,
		"message":  hint,
	})
}

func showResult(c *gin.Context) {
	c.HTML(http.StatusOK, "result.html", gin.H{
		"win":    Store.Win,
		"secret": Store.Secret,
	})
}

func showLeaderboard(c *gin.Context) {
	c.HTML(http.StatusOK, "result.html", nil)
}
