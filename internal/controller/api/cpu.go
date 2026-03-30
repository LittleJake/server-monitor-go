package api

import (
	"net/http"

	"github.com/LittleJake/server-monitor-go/internal/util"
	"github.com/gin-gonic/gin"
)

type CpuAPI struct{}

var Cpu = CpuAPI{}

func (CpuAPI) Get(c *gin.Context) {

	uuid, ok := c.Params.Get("uuid")

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "uuid parameter is required",
		})
		return
	}

	result, err := getCollectionByQuery(c, uuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	load := util.CollectionFormat(result, "Load")
	c.JSON(http.StatusOK, load)
}
