import { forwardRef, type ButtonHTMLAttributes, type ReactNode } from 'react'
import * as Dialog from '@radix-ui/react-dialog'
import { Inbox, RefreshCw, X } from 'lucide-react'
import { cx } from '../lib/cn'
import { toneClass, type Tone } from '../lib/status'

export function Spinner({ className }: { className?: string }) {
  return (
    <span
      role="status"
      aria-label="加载中"
      className={cx('inline-block h-4 w-4 animate-spin rounded-full border-2 border-line border-t-accent', className)}
    />
  )
}

export function PageLoader({ label = '正在加载…' }: { label?: string }) {
  return (
    <div className="flex min-h-[46vh] flex-col items-center justify-center gap-3 text-muted">
      <span className="relative grid h-10 w-10 place-items-center rounded-full border-[1.5px] border-ink font-serif text-[17px] font-bold text-ink">
        F
        <span className="absolute -right-0.5 top-1 h-1.5 w-1.5 rounded-full bg-accent ring-2 ring-paper" />
      </span>
      <div className="flex items-center gap-2 text-[12px]">
        <Spinner />
        <span>{label}</span>
      </div>
    </div>
  )
}

const badgeBase =
  'inline-flex items-center gap-1 whitespace-nowrap rounded-full px-2 py-[3px] text-[9px] font-semibold leading-4'

export function Badge({
  tone = 'neutral',
  children,
  className,
}: {
  tone?: Tone
  children: ReactNode
  className?: string
}) {
  return <span className={cx(badgeBase, toneClass[tone], className)}>{children}</span>
}

const dotTones: Record<Tone, string> = {
  green: 'bg-green',
  orange: 'bg-accent',
  yellow: 'bg-yellow',
  neutral: 'bg-faint',
  purple: 'bg-purple',
  danger: 'bg-danger',
}

export function StatusDot({ tone = 'green', className }: { tone?: Tone; className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cx('inline-block h-1.5 w-1.5 flex-none rounded-full', dotTones[tone], className)}
    />
  )
}

type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'
type ButtonSize = 'sm' | 'md'

const variantClasses: Record<ButtonVariant, string> = {
  primary: 'border-accent bg-accent text-white hover:border-accentdark hover:bg-accentdark',
  secondary: 'border-line bg-transparent text-muted hover:border-[#b3ada1] hover:text-ink',
  ghost: 'border-transparent bg-transparent text-muted hover:text-ink',
  danger: 'border-line bg-transparent text-danger hover:border-danger hover:bg-dangerbg',
}

const sizeClasses: Record<ButtonSize, string> = {
  sm: 'px-2.5 py-1.5 text-[10px]',
  md: 'px-3.5 py-2.5 text-[12px]',
}

export function buttonClass(variant: ButtonVariant = 'secondary', size: ButtonSize = 'sm', className?: string): string {
  return cx(
    'inline-flex items-center justify-center gap-1.5 rounded-[7px] border font-semibold leading-none transition-colors disabled:cursor-not-allowed disabled:opacity-60',
    variantClasses[variant],
    sizeClasses[size],
    className,
  )
}

export const Button = forwardRef<
  HTMLButtonElement,
  ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant; size?: ButtonSize }
>(function Button({ variant = 'secondary', size = 'sm', className, type = 'button', ...props }, ref) {
  return <button ref={ref} type={type} className={buttonClass(variant, size, className)} {...props} />
})

export function EmptyState({
  icon,
  title,
  description,
  action,
  className,
}: {
  icon?: ReactNode
  title: string
  description?: string
  action?: ReactNode
  className?: string
}) {
  return (
    <div className={cx('rounded-xl border border-dashed border-line bg-paper2 px-6 py-10 text-center', className)}>
      <div className="mx-auto mb-3 grid h-10 w-10 place-items-center rounded-full bg-paper text-faint">
        {icon ?? <Inbox className="h-[18px] w-[18px]" aria-hidden="true" />}
      </div>
      <h2 className="font-serif text-[18px] font-semibold text-ink">{title}</h2>
      {description ? <p className="mx-auto mt-2 max-w-md text-[12px] leading-6 text-muted">{description}</p> : null}
      {action ? <div className="mt-5 flex justify-center">{action}</div> : null}
    </div>
  )
}

export function ErrorState({
  title = '暂时无法加载',
  message,
  onRetry,
  retryLabel = '重新加载',
}: {
  title?: string
  message: string
  onRetry?: () => void
  retryLabel?: string
}) {
  return (
    <div className="mx-auto max-w-lg rounded-xl border border-line bg-paper px-6 py-10 text-center">
      <div className="mx-auto mb-3 grid h-10 w-10 place-items-center rounded-full bg-dangerbg text-danger">
        <RefreshCw className="h-[18px] w-[18px]" aria-hidden="true" />
      </div>
      <h2 className="font-serif text-[19px] font-semibold text-ink">{title}</h2>
      <p className="mt-2 text-[12px] leading-6 text-muted">{message}</p>
      {onRetry ? (
        <div className="mt-5">
          <Button variant="secondary" onClick={onRetry}>
            {retryLabel}
          </Button>
        </div>
      ) : null}
    </div>
  )
}

interface AppDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description?: string
  children: ReactNode
  footer?: ReactNode
  className?: string
}

export function AppDialog({ open, onOpenChange, title, description, children, footer, className }: AppDialogProps) {
  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-[rgba(30,42,48,0.45)] animate-fadeIn" />
        <Dialog.Content
          className={cx(
            'fixed left-1/2 top-1/2 z-50 max-h-[86vh] w-[calc(100vw-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-xl border border-line bg-paper p-6 shadow-card animate-slideUp sm:p-7',
            className,
          )}
        >
          <div className="pr-8">
            <Dialog.Title className="font-serif text-[20px] font-semibold leading-snug text-ink">{title}</Dialog.Title>
            {description ? (
              <Dialog.Description className="mt-1.5 text-[12px] leading-6 text-muted">{description}</Dialog.Description>
            ) : (
              <Dialog.Description className="sr-only">{title}</Dialog.Description>
            )}
          </div>
          <Dialog.Close asChild>
            <button
              type="button"
              aria-label="关闭"
              className="absolute right-4 top-4 rounded-full p-1.5 text-faint transition-colors hover:bg-paper2 hover:text-ink"
            >
              <X className="h-4 w-4" aria-hidden="true" />
            </button>
          </Dialog.Close>
          <div className="mt-5">{children}</div>
          {footer ? <div className="mt-6 flex flex-wrap justify-end gap-2">{footer}</div> : null}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
