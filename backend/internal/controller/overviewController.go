package controller

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nonnika/pims/internal/database/dao"
	"github.com/nonnika/pims/internal/database/model"
	"github.com/nonnika/pims/internal/middleware"
)

const (
	defaultOrderTrendDays    = 14
	maxOrderTrendDays        = 90
	defaultDashboardTopLimit = 5
	maxDashboardTopLimit     = 50
)

// OverviewController HomePage 概览相关请求
type OverviewController struct {
	dao *dao.OverviewDao
}

func NewOverviewController(dao *dao.OverviewDao) *OverviewController {
	return &OverviewController{dao: dao}
}

func (o *OverviewController) Summary(ctx *gin.Context) {
	summary, err := o.dao.Summary()
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, summary)
}

func (o *OverviewController) OrderTrend(ctx *gin.Context) {
	days, ok := parseOrderTrendDays(ctx)
	if !ok {
		return
	}

	trend, err := o.dao.OrderTrend(days)
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, trend)
}

// parseOrderTrendDays 解析并校验 days 查询参数（默认 14，范围 [1,90]）。
// 失败时已写入 400 响应并返回 false。
func parseOrderTrendDays(ctx *gin.Context) (int, bool) {
	days := defaultOrderTrendDays
	if value := ctx.Query("days"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "days must be an integer",
			})
			return 0, false
		}
		days = parsed
	}
	if days < 1 || days > maxOrderTrendDays {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "days must be between 1 and 90",
		})
		return 0, false
	}
	return days, true
}

// Dashboard 首页仪表盘聚合接口：一次返回 summary、趋势、货值分布、双 Top 榜单与角色。
func (o *OverviewController) Dashboard(ctx *gin.Context) {
	days, ok := parseOrderTrendDays(ctx)
	if !ok {
		return
	}
	topLimit := defaultDashboardTopLimit
	if value := ctx.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "limit must be an integer",
			})
			return
		}
		topLimit = parsed
	}
	if topLimit < 1 || topLimit > maxDashboardTopLimit {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "limit must be between 1 and 50",
		})
		return
	}

	dashboard, err := o.dao.Dashboard(days, topLimit)
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, dashboard)
}

func (o *OverviewController) CargoByWarehouse(ctx *gin.Context) {
	cargo, err := o.dao.CargoByWarehouse()
	if err != nil {
		log.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, cargo)
}

func (o *OverviewController) RegisterAuthRouter(r *gin.RouterGroup) {
	viewer := middleware.Role(model.RoleAdmin, model.RoleAuditor, model.RoleWarehouse)

	r.GET("/overview/summary", viewer, o.Summary)
	r.GET("/overview/orderTrend", viewer, o.OrderTrend)
	r.GET("/overview/cargoByWarehouse", viewer, o.CargoByWarehouse)
	r.GET("/overview/dashboard", viewer, o.Dashboard)
}
