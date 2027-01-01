import { Dialog } from '@kobalte/core/dialog'
import { useLocation } from '@solidjs/router'
import { createEffect, createMemo, createSignal, merge, type ParentComponent, Show } from 'solid-js'
import { styled } from '/@/components/styled-components'

/**
 * The `transform-origin` with which a dialog, which is in the center of the screen, comes out of the button that opens it.
 */
const focusedPosition = () => {
  const button = document.activeElement
  if (!button || button === document.body) return 'center'
  const { left, top, width, height } = button.getBoundingClientRect()
  const x = left + width / 2 - window.innerWidth / 2
  const y = top + height / 2 - window.innerHeight / 2
  return `calc(50% + ${x}px) calc(50% + ${y}px)`
}

const useModal = (options?: { showCloseButton?: boolean; closeOnClickOutside?: boolean }) => {
  const config = merge({ showCloseButton: false, closeOnClickOutside: true }, options)
  const [isOpen, setIsOpen] = createSignal(false)
  const [origin, setOrigin] = createSignal('center')
  // モーダルを開くときはopen()を呼ぶ
  const open = () => {
    setOrigin(focusedPosition())
    setIsOpen(true)
  }
  // モーダルを閉じるときはclose()を呼ぶ
  const close = () => {
    setIsOpen(false)
  }
  // 遷移したら閉じる (ルートのコンポーネントはパラメータが変わっても使い回されるため、
  // 開いたままだと別のリソースに対する操作になってしまう)
  const location = useLocation()
  const pathname = createMemo(() => location.pathname)
  createEffect(
    pathname,
    () => {
      close()
    },
    { defer: true },
  )

  const Container: ParentComponent<{
    fit?: boolean
  }> = (props) => {
    return (
      // ESC・外側クリック・閉じるボタンはすべて onOpenChange 経由で閉じる
      <Dialog open={isOpen()} onOpenChange={setIsOpen}>
        <Dialog.Portal>
          <Dialog.Overlay class="motion-fade bg-black-alpha-600 fixed inset-0" />
          <div class="fixed inset-0 grid place-items-center p-8 max-md:p-4">
            <Dialog.Content
              onOpenAutoFocus={(e) => {
                // The focus trap can run after the user has already focused a field.
                if (e.currentTarget instanceof HTMLElement && e.currentTarget.contains(document.activeElement)) {
                  e.preventDefault()
                }
              }}
              onPointerDownOutside={(e) => {
                if (!config.closeOnClickOutside) e.preventDefault()
              }}
              as="div"
              style={{ 'transform-origin': origin() }}
              class={[
                'motion-dialog bg-ui-primary relative flex max-h-full w-full max-w-142 flex-col overflow-hidden rounded-xl',
                (props.fit ?? true) ? 'h-auto' : 'h-full',
              ]}
            >
              {props.children}
            </Dialog.Content>
          </div>
        </Dialog.Portal>
      </Dialog>
    )
  }

  const Header: ParentComponent = (props) => {
    return (
      <div class="dialog-header relative flex h-18 w-full shrink-0 items-center px-8 py-2 max-md:px-5">
        <Dialog.Title class="h2-medium text-text-black">{props.children}</Dialog.Title>
        <Show when={config.showCloseButton}>
          <Dialog.CloseButton
            aria-label="閉じる"
            class={[
              'text-text-black absolute top-6 right-6 size-6 cursor-pointer rounded border-none bg-inherit p-0',
              'hover:bg-transparency-primary-hover active:bg-transparency-primary-selected active:text-primary-main',
            ]}
          >
            <div class="i-material-symbols:close shrink-0 text-2xl/6" />
          </Dialog.CloseButton>
        </Show>
      </div>
    )
  }

  const Body: ParentComponent<{
    fit?: boolean
  }> = (props) => {
    return (
      <Dialog.Description
        as="div"
        class={[
          'description flex min-h-0 w-full px-8 py-6 max-md:px-5',
          '[.dialog-header~&]:border-ui-border [.dialog-header~&]:border-t-2',
          (props.fit ?? true) ? 'h-auto items-start overflow-y-auto' : 'h-full overflow-y-hidden',
        ]}
      >
        {props.children}
      </Dialog.Description>
    )
  }

  const Footer = styled(
    'div',
    'flex h-18 w-full shrink-0 items-center justify-end gap-2 px-8 py-2 max-md:px-5 [.description~&]:border-ui-border [.description~&]:border-t-2',
  )

  return {
    Modal: {
      Container,
      Header,
      Body,
      Footer,
    },
    open,
    close,
    isOpen,
  }
}

export default useModal
