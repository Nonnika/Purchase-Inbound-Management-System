package dao

import (
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/nonnika/pims/internal/database/model"
)

type ItemDao struct {
	DB *sqlx.DB
}

func (i *ItemDao) SelectAll() ([]model.Item, error) {
	items := make([]model.Item, 0)
	err := i.DB.Select(&items, `
		select id,name,category_id,price,item_inventory,frozen_inventory,warehouse_id,warning_level,created_at,updated_at
		from items
		order by id desc
	`)
	return items, err
}

func (i *ItemDao) SelectPricesAndInventory(warehouseId int64) ([]model.Item, error) {
	var items []model.Item
	if warehouseId == 0 {
		err := i.DB.Select(&items, "SELECT * FROM items")
		if err != nil {
			return nil, err
		}
	} else {
		err := i.DB.Select(&items, "SELECT * FROM items where warehouse_id = ?", warehouseId)
		if err != nil {
			return nil, err
		}
	}
	return items, nil
}

// SelectByWarehouseId 返回指定仓库的物品（服务端过滤，避免前端拉全表）。
func (i *ItemDao) SelectByWarehouseId(warehouseId int64) ([]model.Item, error) {
	items := make([]model.Item, 0)
	err := i.DB.Select(&items, `
		select id,name,category_id,price,item_inventory,frozen_inventory,warehouse_id,warning_level,created_at,updated_at
		from items
		where warehouse_id = ?
		order by id desc
	`, warehouseId)
	return items, err
}

// CountAll 返回全部仓库物品总数（用于仓库详情页的品类占比统计）。
func (i *ItemDao) CountAll() (int64, error) {
	var total int64
	err := i.DB.Get(&total, "select count(*) from items")
	return total, err
}

// SumCargoValue 在数据库内聚合货值 Σ price × item_inventory（含冻结库存，null 跳过）。
// warehouseId == 0 表示全部仓库（含未分配仓库的物品）。
func (i *ItemDao) SumCargoValue(warehouseId int64) (float64, error) {
	var sum float64
	const query = `
		select coalesce(sum(
			case
				when price is not null and item_inventory is not null then price * item_inventory
				else 0
			end
		), 0)
		from items
	`
	if warehouseId == 0 {
		err := i.DB.Get(&sum, query)
		return sum, err
	}
	err := i.DB.Get(&sum, query+" where warehouse_id = ?", warehouseId)
	return sum, err
}

func (i *ItemDao) SelectPage(page, pageSize int64) ([]model.Item, int64, error) {
	items := make([]model.Item, 0)
	err := i.DB.Select(&items, `
		select id,name,category_id,price,item_inventory,frozen_inventory,warehouse_id,warning_level,created_at,updated_at
		from items
		order by id desc
		limit ? offset ?
	`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	if err := i.DB.Get(&total, "select count(*) from items"); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (i *ItemDao) SelectById(id int64) (*model.Item, error) {
	var item model.Item
	err := i.DB.Get(&item, `
		select id,name,category_id,price,item_inventory,frozen_inventory,warehouse_id,warning_level,created_at,updated_at
		from items
		where id = ?
	`, id)
	return &item, err
}

func (i *ItemDao) Insert(item *model.Item) (int64, error) {
	if item.Name == "" {
		return 0, errors.New("name is required")
	}

	result, err := i.DB.Exec(`
		insert into items(name,category_id,price,item_inventory,frozen_inventory,warehouse_id,warning_level)
		values(?,?,?,?,?,?,?)
	`, item.Name, item.CategoryId, item.Price, normalizeInt64Ptr(item.ItemInventory), normalizeInt64Ptr(item.FrozenInventory), item.WarehouseId, item.WarningLevel)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (i *ItemDao) Update(item *model.Item) (int64, error) {
	query := `
		update items
		set name=:name,category_id=:category_id,price=:price,item_inventory=:item_inventory,frozen_inventory=:frozen_inventory,warehouse_id=:warehouse_id,warning_level=:warning_level
		where id=:id
	`
	exec, err := i.DB.NamedExec(query, item)
	if err != nil {
		return 0, err
	}
	return exec.RowsAffected()
}

func (i *ItemDao) DeleteById(id int64) (int64, error) {
	exec, err := i.DB.Exec("delete from items where id = ?", id)
	if err != nil {
		return 0, err
	}
	return exec.RowsAffected()
}

func normalizeInt64Ptr(value *int64) *int64 {
	if value == nil {
		zero := int64(0)
		return &zero
	}
	return value
}
