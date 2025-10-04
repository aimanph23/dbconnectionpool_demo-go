package controller

import (
	"io"
	"log"
	"net/http"
	"time"

	"github.com/example/dbconnectionpool-demo/database"
	"github.com/example/dbconnectionpool-demo/dto"
	"github.com/gin-gonic/gin"
)

type MonitoringController struct{}

func NewMonitoringController() *MonitoringController {
	return &MonitoringController{}
}

// GetHikariMetrics returns connection pool metrics
// GET /api/monitoring/hikari
func (c *MonitoringController) GetHikariMetrics(ctx *gin.Context) {
	log.Println("Fetching connection pool metrics")

	sqlDB := database.GetSqlDB()
	if sqlDB == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Database not initialized"})
		return
	}

	stats := sqlDB.Stats()

	info := dto.ConnectionPoolInfo{
		PoolName:          "YugabyteConnectionPool",
		MaxOpenConns:      stats.MaxOpenConnections,
		OpenConns:         stats.OpenConnections,
		InUse:             stats.InUse,
		Idle:              stats.Idle,
		WaitCount:         stats.WaitCount,
		WaitDuration:      stats.WaitDuration.Milliseconds(),
		MaxIdleClosed:     stats.MaxIdleClosed,
		MaxLifetimeClosed: stats.MaxLifetimeClosed,
		Status:            "healthy",
		Timestamp:         time.Now().UnixMilli(),
	}

	log.Printf("Connection pool metrics - Active: %d, Idle: %d, Total: %d, Waiting: %d",
		info.InUse, info.Idle, info.OpenConns, info.WaitCount)

	ctx.JSON(http.StatusOK, info)
}

// GetHikariDetailsMap returns detailed connection pool statistics
// GET /api/monitoring/hikari/details
func (c *MonitoringController) GetHikariDetailsMap(ctx *gin.Context) {
	log.Println("Fetching detailed connection pool metrics")

	sqlDB := database.GetSqlDB()
	if sqlDB == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Database not initialized",
		})
		return
	}

	stats := sqlDB.Stats()

	// Calculate utilization percentage
	var utilization float64
	if stats.MaxOpenConnections > 0 {
		utilization = float64(stats.InUse) * 100.0 / float64(stats.MaxOpenConnections)
	}

	details := gin.H{
		"poolName": "YugabyteConnectionPool",
		"status":   "healthy",
		"currentState": gin.H{
			"totalConnections":          stats.OpenConnections,
			"activeConnections":         stats.InUse,
			"idleConnections":           stats.Idle,
			"threadsAwaitingConnection": stats.WaitCount,
		},
		"configuration": gin.H{
			"maximumPoolSize": stats.MaxOpenConnections,
			"minimumIdle":     "N/A",
		},
		"health": gin.H{
			"poolUtilization":    utilization,
			"hasWaitingThreads":  stats.WaitCount > 0,
			"isPoolFull":         stats.OpenConnections >= stats.MaxOpenConnections,
			"hasIdleConnections": stats.Idle > 0,
		},
		"statistics": gin.H{
			"waitCount":         stats.WaitCount,
			"waitDuration":      stats.WaitDuration.Milliseconds(),
			"maxIdleClosed":     stats.MaxIdleClosed,
			"maxLifetimeClosed": stats.MaxLifetimeClosed,
		},
		"timestamp": time.Now().UnixMilli(),
	}

	ctx.JSON(http.StatusOK, details)
}

// GetQuickStatus returns a simplified status check
// GET /api/monitoring/hikari/status
func (c *MonitoringController) GetQuickStatus(ctx *gin.Context) {
	sqlDB := database.GetSqlDB()
	if sqlDB == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Database not initialized"})
		return
	}

	stats := sqlDB.Stats()

	status := dto.QuickStatus{
		Active:  stats.InUse,
		Idle:    stats.Idle,
		Total:   stats.OpenConnections,
		Waiting: stats.WaitCount,
		Max:     stats.MaxOpenConnections,
		Healthy: stats.WaitCount == 0,
	}

	ctx.JSON(http.StatusOK, status)
}

// StreamHikariMetrics streams real-time metrics using Server-Sent Events (SSE)
// GET /api/monitoring/hikari/stream
func (c *MonitoringController) StreamHikariMetrics(ctx *gin.Context) {
	log.Println("New SSE connection established")

	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("Access-Control-Allow-Origin", "*")

	// Create a channel to signal when to stop
	stopChan := make(chan bool)

	// Handle client disconnect
	ctx.Stream(func(w io.Writer) bool {
		select {
		case <-stopChan:
			return false
		default:
			sqlDB := database.GetSqlDB()
			if sqlDB != nil {
				stats := sqlDB.Stats()

				// Calculate utilization percentage
				var utilization float64
				if stats.MaxOpenConnections > 0 {
					utilization = float64(stats.InUse) * 100.0 / float64(stats.MaxOpenConnections)
				}

				metrics := gin.H{
					"timestamp":   time.Now().UnixMilli(),
					"active":      stats.InUse,
					"idle":        stats.Idle,
					"total":       stats.OpenConnections,
					"waiting":     stats.WaitCount,
					"max":         stats.MaxOpenConnections,
					"utilization": utilization,
					"healthy":     stats.WaitCount == 0,
				}

				ctx.SSEvent("metrics", metrics)
			}
			time.Sleep(500 * time.Millisecond)
			return true
		}
	})
}

// Health check endpoint
// GET /api/monitoring/health
func (c *MonitoringController) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Monitoring API is running!"})
}
