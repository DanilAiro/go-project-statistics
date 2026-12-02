package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewAPIHandler() *gin.Engine {
	router := gin.Default()

	router.GET("/api/get-account", getAccount)
	router.GET("/api/get-account-by-name", getAccountByName)
	router.GET("/api/get-player-matches", getPlayerMatches)
	router.GET("/api/get-match-info", getMatchInfo)
	router.GET("/api/get-mmr", getMMR)

	return router
}

func getAccount(c *gin.Context) {
	// проверить наличие параметров
	puuid, isExist := c.Params.Get("puuid")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "puuid is not given"})
	}

	force, isExist := c.Params.Get("force")
	if force == "" {
		force = "false"
	} else if force != "true" || force != "false" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "force is incorrect"})
	}

	// проверить наличие аккаунта в базе

	// запросить данные из сервиса riot-api
}

func getAccountByName(c *gin.Context) {
	// проверить наличие параметров
	name, isExist := c.Params.Get("name")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is not given"})
	}

	tag, isExist := c.Params.Get("tag")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tag is not given"})
	}

	force, isExist := c.Params.Get("force")
	if force == "" {
		force = "false"
	} else if force != "true" || force != "false" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "force is incorrect"})
	}

	// проверить наличие аккаунта в базе

	// запросить данные из сервиса riot-api
}

func getPlayerMatches(c *gin.Context) {
	// проверить наличие параметров
	puuid, isExist := c.Params.Get("puuid")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "puuid is not given"})
	}

	affinity, isExist := c.Params.Get("affinity")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "affinity is not given"})
	}

	platform, isExist := c.Params.Get("platform")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform is not given"})
	}

	mode, _ := c.Params.Get("mode")
	mapName, _ := c.Params.Get("mapName")
	size, _ := c.Params.Get("size")
	start, _ := c.Params.Get("start")

	// проверить наличие матча в базе

	// запросить данные из сервиса riot-api
}

func getMatchInfo(c *gin.Context) {
	// проверить наличие параметров
	affinity, isExist := c.Params.Get("affinity")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "affinity is not given"})
	}

	matchID, isExist := c.Params.Get("matchID")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "matchID is not given"})
	}

	// проверить наличие матча в базе

	// запросить данные из сервиса riot-api
}

func getMMR(c *gin.Context) {
	// проверить наличие параметров
	puuid, isExist := c.Params.Get("puuid")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "puuid is not given"})
	}

	affinity, isExist := c.Params.Get("affinity")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "affinity is not given"})
	}

	platform, isExist := c.Params.Get("platform")
	if !isExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform is not given"})
	}

	// проверить наличие ммр в базе

	// запросить данные из сервиса riot-api
}
