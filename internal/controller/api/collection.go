package api

import (
	"strconv"
	"time"

	"github.com/LittleJake/server-monitor-go/internal/util"
	"github.com/elliotchance/orderedmap/v3"
	"github.com/gin-gonic/gin"
)

func getCollectionByQuery(c *gin.Context, uuid string) (*orderedmap.OrderedMap[int64, util.CollectionData], error) {
	if uuid == "" {
		return nil, nil
	}

	if startStr, endStr := c.Query("start"), c.Query("end"); startStr != "" && endStr != "" {
		start, err1 := strconv.ParseInt(startStr, 10, 64)
		end, err2 := strconv.ParseInt(endStr, 10, 64)
		if err1 == nil && err2 == nil {
			return util.GetCollectionByTime(uuid, false, start, end)
		}
	}

	if dateStr := c.Query("date"); dateStr != "" {
		if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := t.Unix()
			end := t.Add(24 * time.Hour).Unix()
			// util.GetCollectionByTime uses inclusive range
			return util.GetCollectionByTime(uuid, false, start, end)
		}
	}

	return util.GetCollection(uuid, false)
}
