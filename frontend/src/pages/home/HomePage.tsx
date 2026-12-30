import { useCallback, useEffect, useMemo, useState } from 'react'
import { overviewApi } from '@/api/overview'
import { toApiError, type ApiError } from '@/api/errors'
import { getCurrentUser } from '@/api/auth'
import type {
  CargoByWarehouse as CargoByWarehouseData,
  DashboardLowInventoryItem,
  DashboardTopValueItem,
  OrderTrend,
  OverviewSummary,
} from '@/types/overview'
import { ROLE_ID, type Role } from '@/types/role'
import { Button } from '@/components/ui/Button/Button'
import { Tag } from '@/components/ui/Tag/Tag'
import { ErrorBanner } from '@/components/ui/ErrorBanner/ErrorBanner'
import { KpiStrip } from './KpiStrip'
import { OrderTrendChart } from './OrderTrendChart'
import { CargoByWarehouse } from './CargoByWarehouse'
import { LowInventoryRank } from './LowInventoryRank'
import { OrderStatusPanel } from './OrderStatusPanel'
import { TopValueItems } from './TopValueItems'
import { ShortcutGrid } from './ShortcutGrid'
import styles from './HomePage.module.css'

type LoadState = 'loading' | 'error' | 'ready'

/**
 * HomePage —— 运营仪表盘容器。
 *
 * 后端 `/overview/dashboard` 一次请求返回首页全部数据（summary + 趋势 +
 * 货值分布 + 双 Top 榜单 + 角色），替代原先 7 个并发请求与全量 items /
 * warehouses 拉取；传输量与物品数量无关。
 */
export function HomePage() {
  const user = getCurrentUser()
  const roleId = user?.role_id ?? 0
  const canViewOverview =
    roleId === ROLE_ID.ADMIN || roleId === ROLE_ID.AUDITOR || roleId === ROLE_ID.WAREHOUSE

  const [summary, setSummary] = useState<OverviewSummary | null>(null)
  const [roles, setRoles] = useState<Role[]>([])
  const [trend, setTrend] = useState<OrderTrend | null>(null)
  const [cargoByWh, setCargoByWh] = useState<CargoByWarehouseData | null>(null)
  const [lowInventoryTop, setLowInventoryTop] = useState<DashboardLowInventoryItem[] | null>(null)
  const [topValueItems, setTopValueItems] = useState<DashboardTopValueItem[] | null>(null)
  const [state, setState] = useState<LoadState>('loading')
  const [error, setError] = useState<ApiError | null>(null)
  const [updatedAt, setUpdatedAt] = useState<Date | null>(null)

  const load = useCallback(async () => {
    setState('loading')
    setError(null)
    if (!canViewOverview) {
      setSummary(null)
      setRoles([])
      setTrend(null)
      setCargoByWh(null)
      setLowInventoryTop(null)
      setTopValueItems(null)
      setUpdatedAt(new Date())
      setState('ready')
      return
    }
    try {
      const dash = await overviewApi.dashboard(14, 5)
      setSummary(dash.summary)
      setRoles(dash.roles)
      setTrend(dash.orderTrend)
      setCargoByWh(dash.cargoByWarehouse)
      setLowInventoryTop(dash.lowInventoryTop)
      setTopValueItems(dash.topValueItems)
      setUpdatedAt(new Date())
      setState('ready')
    } catch (err) {
      setError(toApiError(err))
      setState('error')
    }
  }, [canViewOverview])

  useEffect(() => {
    void load()
  }, [load])

  const roleName = useMemo(() => {
    const m = new Map<number, string>()
    roles.forEach((r) => m.set(r.id, r.name))
    return m
  }, [roles])

  const greeting = user ? `欢迎回来，${user.real_name || user.username}` : '欢迎回来'

  return (
    <section className="section">
      <div className="container">
        <div className={styles.header}>
          <div>
            <div className="section-label">控制台</div>
            <h1 className={styles.title}>概览</h1>
            <div className={styles.subtitle}>
              <span>{greeting}</span>
              {user && (
                <>
                  <span className={styles.dot} aria-hidden>
                    ·
                  </span>
                  <Tag kind="blue">{roleName.get(user.role_id) ?? `角色 #${user.role_id}`}</Tag>
                </>
              )}
            </div>
          </div>
          <div className={styles.headerActions}>
            {updatedAt && state === 'ready' && (
              <span className={styles.updatedAt}>更新于 {formatClock(updatedAt)}</span>
            )}
            <Button variant="tertiary" onClick={() => void load()} disabled={state === 'loading'}>
              {state === 'loading' ? '加载中…' : '刷新'}
            </Button>
          </div>
        </div>

        {state === 'error' ? (
          <ErrorBanner
            error={error ?? toApiError(new Error('加载失败'))}
            prefix="无法加载控制台数据"
            action={
              <Button variant="tertiary" onClick={() => void load()}>
                重试
              </Button>
            }
          />
        ) : state === 'loading' ? (
          <p className={styles.muted}>正在加载控制台数据…</p>
        ) : state === 'ready' && !canViewOverview ? (
          <ShortcutGrid roleId={roleId} />
        ) : summary ? (
          <>
            <KpiStrip
              cargoValue={summary.cargo_total}
              itemTotal={summary.item_total}
              pendingAudit={summary.pending_audit}
              purchaseRequesting={summary.purchase_requesting}
              outboundRequesting={summary.outbound_requesting}
            />

            <OrderTrendChart trend={trend} error={null} />

            <div className={styles.duo}>
              <CargoByWarehouse data={cargoByWh} error={null} />
              <LowInventoryRank rows={lowInventoryTop} />
            </div>

            <div className={styles.duo}>
              <OrderStatusPanel summary={summary} />
              <TopValueItems rows={topValueItems} />
            </div>

            <ShortcutGrid roleId={roleId} />
          </>
        ) : null}
      </div>
    </section>
  )
}

/** HH:mm (local) for the "updated at" caption. */
function formatClock(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}
