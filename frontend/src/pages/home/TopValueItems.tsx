import type { ReactNode } from 'react'
import type { DashboardTopValueItem } from '@/types/overview'
import shared from './shared.module.css'
import styles from './TopValueItems.module.css'

interface TopValueItemsProps {
  rows: DashboardTopValueItem[] | null
}

/** ¥ 紧凑格式。 */
function fmt(value: number): string {
  if (!Number.isFinite(value)) return '—'
  if (value >= 1e8) return `¥${(value / 1e8).toFixed(2)}亿`
  if (value >= 1e4) return `¥${(value / 1e4).toFixed(1)}万`
  return `¥${value.toLocaleString('zh-CN', { maximumFractionDigits: 2 })}`
}

/**
 * 高货值物品 Top5：后端 `/overview/dashboard` 已按 price×item_inventory 降序返回 Top N。
 * rows=null 表示加载中/失败。
 */
export function TopValueItems({ rows }: TopValueItemsProps) {
  let body: ReactNode
  if (rows === null) {
    body = <p className={shared.muted}>正在加载高货值物品…</p>
  } else {
    body =
      rows.length === 0 ? (
        <p className={shared.muted}>暂无物品数据。</p>
      ) : (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>物品</th>
              <th className={styles.num}>单价</th>
              <th className={styles.num}>库存</th>
              <th className={styles.num}>货值</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.id}>
                <td className={styles.name} title={row.name}>
                  {row.name}
                </td>
                <td className={styles.num}>{fmt(row.price)}</td>
                <td className={styles.num}>{row.item_inventory ?? '—'}</td>
                <td className={`${styles.num} ${styles.value}`}>{fmt(row.value)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )
  }

  return (
    <section className={shared.panel}>
      <div className={shared.panelHead}>
        <h2 className={shared.panelTitle}>高货值物品</h2>
      </div>
      {body}
    </section>
  )
}
