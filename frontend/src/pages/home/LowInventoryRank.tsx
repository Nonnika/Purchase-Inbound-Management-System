import type { ReactNode } from 'react'
import type { DashboardLowInventoryItem } from '@/types/overview'
import shared from './shared.module.css'
import styles from './LowInventoryRank.module.css'

interface LowInventoryRankProps {
  rows: DashboardLowInventoryItem[] | null
}

/**
 * 库存预警排行 Top5：后端 `/overview/dashboard` 已按缺口降序返回 Top N。
 * rows=null 表示加载中/失败；空数组显示暂无预警。
 */
export function LowInventoryRank({ rows }: LowInventoryRankProps) {
  let body: ReactNode
  if (rows === null) {
    body = <p className={shared.muted}>正在加载库存预警…</p>
  } else {
    body =
      rows.length === 0 ? (
        <p className={shared.muted}>暂无库存预警。</p>
      ) : (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>物品</th>
              <th className={styles.num}>库存</th>
              <th className={styles.num}>预警值</th>
              <th className={styles.num}>缺口</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.id}>
                <td className={styles.name} title={row.name}>
                  {row.name}
                </td>
                <td className={styles.num}>{row.item_inventory}</td>
                <td className={styles.num}>{row.warning_level}</td>
                <td className={`${styles.num} ${styles.gap}`}>{row.gap}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )
  }

  return (
    <section className={shared.panel}>
      <div className={shared.panelHead}>
        <h2 className={shared.panelTitle}>库存预警排行</h2>
      </div>
      {body}
    </section>
  )
}
