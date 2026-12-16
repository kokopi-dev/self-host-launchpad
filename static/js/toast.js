(() => {
  const maxVisible = 3
  const duration = 3000
  const exitDelay = 180
  const queue = []
  let visible = 0

  function viewport() {
    return document.querySelector('[data-toast-viewport]')
  }

  function show(message) {
    const container = viewport()
    if (!container) return

    const toast = document.createElement('div')
    toast.className = 'toast'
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

  function error(message) {
    queue.push(message || 'Request failed')
    drain()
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

  window.toast = { error }
})()
