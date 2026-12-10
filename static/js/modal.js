(() => {
  const closeDelay = 220
  let closeTimer = 0
  let lastFocus = null
  let previousBodyOverflow = ''

  function getModal() {
    return document.querySelector('[data-modal]')
  }

  function getPanel(modal) {
    return modal?.querySelector('.modal-panel') || null
  }

  function isOpen(modal) {
    return modal?.dataset.state === 'open' || modal?.dataset.state === 'opening'
  }

  function openModal(modal = getModal(), trigger = document.activeElement) {
    if (!modal || isOpen(modal)) return

    window.clearTimeout(closeTimer)
    if (trigger instanceof HTMLElement) {
      lastFocus = trigger
    }
    previousBodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    modal.hidden = false
    modal.setAttribute('aria-hidden', 'false')
    modal.dataset.state = 'opening'

    window.requestAnimationFrame(() => {
      window.requestAnimationFrame(() => {
        modal.dataset.state = 'open'
        getPanel(modal)?.focus()
      })
    })
  }

  function closeModal(modal = getModal()) {
    if (!modal || (!isOpen(modal) && modal.dataset.state !== 'closing')) return

    window.clearTimeout(closeTimer)
    modal.dataset.state = 'closing'
    closeTimer = window.setTimeout(() => {
      modal.dataset.state = 'closed'
      modal.setAttribute('aria-hidden', 'true')
      modal.hidden = true
      document.body.style.overflow = previousBodyOverflow
      if (lastFocus instanceof HTMLElement) {
        lastFocus.focus()
      }
      lastFocus = null
    }, closeDelay)
  }

  document.addEventListener('click', (event) => {
    const target = event.target
    if (!(target instanceof Element)) return

    const trigger = target.closest('[data-modal-open]')
    if (trigger instanceof HTMLElement) {
      event.preventDefault()
      openModal(getModal(), trigger)
      return
    }

    const modal = target.closest('[data-modal]')
    if (!modal) return
    if (target.closest('[data-modal-close]') || target === modal.querySelector('.modal-viewport')) {
      closeModal(modal)
    }
  })

  document.addEventListener('htmx:after:swap', (event) => {
    const trigger = event.target
    const swapTarget = event.detail?.ctx?.target
    if (
      trigger instanceof HTMLElement &&
      trigger.matches('[data-modal-open-on-swap]') &&
      swapTarget instanceof Element &&
      swapTarget.matches('[data-modal-body]')
    ) {
      openModal(getModal(), trigger)
    }
  })

  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') {
      closeModal()
    }
  })

  window.modal = { open: openModal, close: closeModal }
})()
