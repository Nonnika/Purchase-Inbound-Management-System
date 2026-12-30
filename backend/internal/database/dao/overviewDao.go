package dao

import (
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nonnika/pims/internal/database/model"
)

// OverviewDao 用于 HomePage 概览统计
type OverviewDao struct {
	DB *sqlx.DB
}

// OverviewSummary HomePage 概览汇总数据
type OverviewSummary struct {
	ItemTotal          int64 `json:"item_total" db:"item_total"`
	LowInventoryCount  int64 `json:"low_inventory_count" db:"low_inventory_count"`
	PendingAudit       int64 `json:"pending_audit" db:"pending_audit"`
	PurchaseRequesting int64 `json:"purchase_requesting" db:"purchase_requesting"`
	OutboundRequesting int64 `json:"outbound_requesting" db:"outbound_requesting"`
	AuditApproved      int64 `json:"audit_approved" db:"audit_approved"`
	AuditRejected      int64 `json:"audit_rejected" db:"audit_rejected"`
	WarehouseReceived  int64 `json:"warehouse_received" db:"warehouse_received"`
	WarehouseShipped   int64 `json:"warehouse_shipped" db:"warehouse_shipped"`
	// CargoTotal 与 CalSum?id=0 同口径：Σ price × item_inventory（含冻结，null 跳过）。
	CargoTotal float64 `json:"cargo_total" db:"cargo_total"`
}

// OrderTrendBucket 订单趋势单日聚合数据
type OrderTrendBucket struct {
	Date  string `json:"date" db:"date"`
	Count int64  `json:"count" db:"count"`
}

// OrderTrend HomePage 订单趋势数据
type OrderTrend struct {
	Days    int                `json:"days"`
	Buckets []OrderTrendBucket `json:"buckets"`
}

// CargoByWarehouseRow 单仓货值聚合数据
type CargoByWarehouseRow struct {
	WarehouseID int64   `json:"warehouse_id" db:"warehouse_id"`
	Name        string  `json:"name" db:"name"`
	Sum         float64 `json:"sum" db:"sum"`
}

// CargoByWarehouse HomePage 仓库货值分布数据
type CargoByWarehouse struct {
	Warehouses []CargoByWarehouseRow `json:"warehouses"`
	Total      float64               `json:"total"`
}

// DashboardLowInventoryItem 首页库存预警 Top 项（与前端 lowInventoryTop 同口径）。
type DashboardLowInventoryItem struct {
	ID            int64  `json:"id" db:"id"`
	Name          string `json:"name" db:"name"`
	ItemInventory int64  `json:"item_inventory" db:"item_inventory"`
	WarningLevel  int64  `json:"warning_level" db:"warning_level"`
	Gap           int64  `json:"gap" db:"gap"`
}

// DashboardTopValueItem 首页高货值物品 Top 项（按 price×item_inventory 降序）。
type DashboardTopValueItem struct {
	ID            int64   `json:"id" db:"id"`
	Name          string  `json:"name" db:"name"`
	Price         float64 `json:"price" db:"price"`
	ItemInventory *int64  `json:"item_inventory" db:"item_inventory"`
	Value         float64 `json:"value" db:"value"`
}

// OverviewDashboard 首页仪表盘聚合响应：一次请求返回全部首页数据。
type OverviewDashboard struct {
	Summary          *OverviewSummary            `json:"summary"`
	OrderTrend       *OrderTrend                 `json:"orderTrend"`
	CargoByWarehouse *CargoByWarehouse           `json:"cargoByWarehouse"`
	LowInventoryTop  []DashboardLowInventoryItem `json:"lowInventoryTop"`
	TopValueItems    []DashboardTopValueItem     `json:"topValueItems"`
	Roles            []model.Role                `json:"roles"`
}

// Summary 返回 HomePage 所需的各类数量统计。
// items 与 orders 各只扫描一次（条件聚合），避免原先 9 个标量子查询的多次扫描。
func (o *OverviewDao) Summary() (*OverviewSummary, error) {
	var summary OverviewSummary
	err := o.DB.Get(&summary, `
		select
			ic.item_total,
			ic.low_inventory_count,
			ic.cargo_total,
			oc.pending_audit,
			oc.purchase_requesting,
			oc.outbound_requesting,
			oc.audit_approved,
			oc.audit_rejected,
			oc.warehouse_received,
			oc.warehouse_shipped
		from (
			select
				count(*) as item_total,
				coalesce(sum(case when warning_level is not null and coalesce(item_inventory, 0) <= warning_level then 1 else 0 end), 0) as low_inventory_count,
				coalesce(sum(case when price is not null and item_inventory is not null then price * item_inventory else 0 end), 0) as cargo_total
			from items
		) ic
		cross join (
			select
				coalesce(sum(case when status in (?, ?) then 1 else 0 end), 0) as pending_audit,
				coalesce(sum(case when status = ? then 1 else 0 end), 0) as purchase_requesting,
				coalesce(sum(case when status = ? then 1 else 0 end), 0) as outbound_requesting,
				coalesce(sum(case when status = ? then 1 else 0 end), 0) as audit_approved,
				coalesce(sum(case when status = ? then 1 else 0 end), 0) as audit_rejected,
				coalesce(sum(case when status = ? then 1 else 0 end), 0) as warehouse_received,
				coalesce(sum(case when status = ? then 1 else 0 end), 0) as warehouse_shipped
			from orders
		) oc
	`, OrderStepPurchaseRequested, OrderStepOutboundRequested, OrderStepPurchaseRequested, OrderStepOutboundRequested, OrderStepAuditApproved, OrderStepAuditRejected, OrderStepWarehouseReceived, OrderStepWarehouseShipped)
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

// OrderTrend 返回最近 days 天内未软删订单的每日新建数量
func (o *OverviewDao) OrderTrend(days int) (*OrderTrend, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	start := today.AddDate(0, 0, -days+1)
	end := today.AddDate(0, 0, 1)

	rows := make([]OrderTrendBucket, 0)
	err := o.DB.Select(&rows, `
		select date_format(created_at, '%Y-%m-%d') as date, count(*) as count
		from orders
		where status <> ? and created_at >= ? and created_at < ?
		group by date_format(created_at, '%Y-%m-%d')
		order by date asc
	`, OrderStepDeleted, start, end)
	if err != nil {
		return nil, err
	}

	countByDate := make(map[string]int64, len(rows))
	for _, row := range rows {
		countByDate[row.Date] = row.Count
	}

	buckets := make([]OrderTrendBucket, 0, days)
	for day := 0; day < days; day++ {
		date := start.AddDate(0, 0, day).Format(time.DateOnly)
		buckets = append(buckets, OrderTrendBucket{
			Date:  date,
			Count: countByDate[date],
		})
	}

	return &OrderTrend{
		Days:    days,
		Buckets: buckets,
	}, nil
}

// CargoByWarehouse 返回各仓库按 CalSum 口径统计的货值分布
func (o *OverviewDao) CargoByWarehouse() (*CargoByWarehouse, error) {
	warehouses := make([]CargoByWarehouseRow, 0)
	err := o.DB.Select(&warehouses, `
		select
			w.id as warehouse_id,
			w.name as name,
			coalesce(sum(
				case
					when i.price is not null and i.item_inventory is not null then i.price * i.item_inventory
					else 0
				end
			), 0) as sum
		from warehouses w
		left join items i on i.warehouse_id = w.id
		group by w.id, w.name
		order by w.id asc
	`)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, warehouse := range warehouses {
		total += warehouse.Sum
	}

	return &CargoByWarehouse{
		Warehouses: warehouses,
		Total:      total,
	}, nil
}

// LowInventoryTop 返回库存预警 Top N（item_inventory <= warning_level，按缺口降序）。
func (o *OverviewDao) LowInventoryTop(limit int) ([]DashboardLowInventoryItem, error) {
	if limit <= 0 {
		limit = 5
	}
	rows := make([]DashboardLowInventoryItem, 0)
	err := o.DB.Select(&rows, `
		select
			id,
			name,
			item_inventory,
			warning_level,
			(warning_level - item_inventory) as gap
		from items
		where warning_level is not null
		  and item_inventory is not null
		  and item_inventory <= warning_level
		order by gap desc, id desc
		limit ?
	`, limit)
	return rows, err
}

// TopValueItems 返回高货值物品 Top N（按 price × item_inventory 降序）。
func (o *OverviewDao) TopValueItems(limit int) ([]DashboardTopValueItem, error) {
	if limit <= 0 {
		limit = 5
	}
	rows := make([]DashboardTopValueItem, 0)
	err := o.DB.Select(&rows, `
		select
			id,
			name,
			price,
			item_inventory,
			(price * coalesce(item_inventory, 0)) as value
		from items
		where price is not null
		order by value desc, id desc
		limit ?
	`, limit)
	return rows, err
}

// Roles 返回角色列表，供首页显示当前用户角色名。
func (o *OverviewDao) Roles() ([]model.Role, error) {
	roles := make([]model.Role, 0)
	err := o.DB.Select(&roles, "select id,name,code,coalesce(description, '') as description,created_at from roles order by id asc")
	return roles, err
}

// Dashboard 并行聚合首页全部数据，把 7 个客户端请求合并为 1 个。
func (o *OverviewDao) Dashboard(days, topLimit int) (*OverviewDashboard, error) {
	if topLimit <= 0 {
		topLimit = 5
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		summary  *OverviewSummary
		trend    *OrderTrend
		cargo    *CargoByWarehouse
		lowTop   []DashboardLowInventoryItem
		valTop   []DashboardTopValueItem
		roles    []model.Role
	)
	record := func(err error) {
		if err == nil {
			return
		}
		mu.Lock()
		if firstErr == nil {
			firstErr = err
		}
		mu.Unlock()
	}

	wg.Add(6)
	go func() {
		defer wg.Done()
		v, err := o.Summary()
		record(err)
		summary = v
	}()
	go func() {
		defer wg.Done()
		v, err := o.OrderTrend(days)
		record(err)
		trend = v
	}()
	go func() {
		defer wg.Done()
		v, err := o.CargoByWarehouse()
		record(err)
		cargo = v
	}()
	go func() {
		defer wg.Done()
		v, err := o.LowInventoryTop(topLimit)
		record(err)
		lowTop = v
	}()
	go func() {
		defer wg.Done()
		v, err := o.TopValueItems(topLimit)
		record(err)
		valTop = v
	}()
	go func() {
		defer wg.Done()
		v, err := o.Roles()
		record(err)
		roles = v
	}()
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	return &OverviewDashboard{
		Summary:          summary,
		OrderTrend:       trend,
		CargoByWarehouse: cargo,
		LowInventoryTop:  lowTop,
		TopValueItems:    valTop,
		Roles:            roles,
	}, nil
}
