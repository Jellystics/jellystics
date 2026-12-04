import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useMutation } from '@tanstack/react-query'
import { Send } from 'lucide-react'
import { Button, Card, CardBody, CardHeader, Switch, toast } from '@/ui'
import { apiFetch } from '@/lib/api'
import { currentSubscription, disablePush, enablePush, isStandalone, pushSupported } from '@/lib/push'
import { errorMessage } from '../net'
import styles from '../SettingsPage.module.css'

/** Playback notifications: only offered in the installed PWA. */
export function NotificationsSection() {
  const { t, i18n } = useTranslation()
  const standalone = isStandalone()
  const supported = pushSupported()
  const [enabled, setEnabled] = useState<boolean | null>(null)
  const [denied, setDenied] = useState(() => supported && Notification.permission === 'denied')

  useEffect(() => {
    if (!standalone || !supported) return
    let alive = true
    currentSubscription()
      .then((s) => { if (alive) setEnabled(!!s && Notification.permission === 'granted') })
      .catch(() => { if (alive) setEnabled(false) })
    return () => { alive = false }
  }, [standalone, supported])

  const toggle = useMutation({
    mutationFn: async (on: boolean) => {
      if (!on) { await disablePush(); return false }
      const perm = await enablePush(i18n.resolvedLanguage || 'en')
      setDenied(perm === 'denied')
      return perm === 'granted'
    },
    onSuccess: (on) => setEnabled(on),
    onError: (e) => toast.error(errorMessage(e, t('app.settings.notifications.error'))),
  })

  const test = useMutation({
    mutationFn: () => apiFetch<{ sent: number }>('/push/test', { method: 'POST' }),
    onSuccess: (r) => (r?.sent ? toast.success(t('app.settings.notifications.testSent')) : toast.error(t('app.settings.notifications.testNone'))),
    onError: (e) => toast.error(errorMessage(e, t('app.settings.notifications.error'))),
  })

  let body
  if (!standalone) {
    body = <p className={styles.status}>{t('app.settings.notifications.notInstalled')}</p>
  } else if (!supported) {
    body = <p className={styles.status}>{t('app.settings.notifications.unsupported')}</p>
  } else {
    body = (
      <div className={styles.form}>
        <div className={styles.row}>
          <Switch
            checked={!!enabled}
            onCheckedChange={(on) => { if (!toggle.isPending) toggle.mutate(on) }}
            label={t('app.settings.notifications.toggle')}
          />
        </div>
        {denied && <p className={styles.status} role="alert">{t('app.settings.notifications.denied')}</p>}
        {enabled && (
          <div className={styles.row}>
            <Button icon={<Send size={16} strokeWidth={1.6} />} onClick={() => test.mutate()} disabled={test.isPending}>
              {t('app.settings.notifications.test')}
            </Button>
          </div>
        )}
      </div>
    )
  }

  return (
    <div className={styles.stack}>
      <Card>
        <CardHeader title={t('app.settings.notifications.title')} subtitle={t('app.settings.notifications.subtitle')} />
        <CardBody>{body}</CardBody>
      </Card>
    </div>
  )
}
