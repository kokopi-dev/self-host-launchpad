(() => {
  const maxVisible = 3
  const duration = 3000
  const exitDelay = 180
  const queue = []
  let visible = 0

  function viewport() {
    return document.querySelector('[data-toast-viewport]')
  }

  function show(toastData) {
    const { message, kind } = toastData
    const container = viewport()
    if (!container) return

    const toast = document.createElement('div')
    toast.className = 'toast'
    toast.dataset.kind = kind
    toast.dataset.state = 'opening'
    toast.setAttribute('role', 'alert')
    toast.textContent = message
    container.append(toast)
    visible += 1

    requestAnimationFrame(() => {
      toast.dataset.state = 'open'
    })
    window.setTimeout(() => {
      toast.dataset.state = 'closing'
      window.setTimeout(() => {
        toast.remove()
        visible -= 1
        drain()
      }, exitDelay)
    }, duration)
  }

  function drain() {
    while (visible < maxVisible && queue.length > 0) {
      show(queue.shift())
    }
  }

  function enqueue(message, kind = 'error') {
    queue.push({ message: message || 'Request failed', kind })
    drain()
  }

  function error(message) {
    enqueue(message, 'error')
  }

  function success(message) {
    enqueue(message, 'success')
  }

  document.addEventListener('htmx:response:error', (event) => {
    if (event.detail?.ctx) event.detail.ctx.swap = 'none'
    const text = event.detail?.ctx?.text
    try {
      error(JSON.parse(text).error)
    } catch {
      error('Request failed')
    }
  })

  document.addEventListener('toast', (event) => {
    if (event.detail?.kind === 'success') {
      success(event.detail.message)
    } else {
      error(event.detail?.message)
    }
  })

  window.toast = { error, success }
})()
