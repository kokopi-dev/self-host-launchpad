(() => {
  async function copyText(text) {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return
    }

    const input = document.createElement('textarea')
    input.value = text
    input.style.position = 'fixed'
    input.style.opacity = '0'
    document.body.append(input)
    input.select()
    const copied = document.execCommand('copy')
    input.remove()
    if (!copied) throw new Error('copy failed')
  }

  document.addEventListener('click', async (event) => {
    const target = event.target
    if (!(target instanceof Element)) return

    const button = target.closest('[data-copy-target]')
    if (!(button instanceof HTMLButtonElement)) return

    const selector = button.dataset.copyTarget
    const source = selector ? document.querySelector(selector) : null
    const status = button.closest('[data-copy-controls]')?.querySelector('[data-copy-status]')
    if (!source) return

    try {
      await copyText(source.textContent || '')
      if (status) status.textContent = 'Copied'
    } catch {
      if (status) status.textContent = 'Copy failed'
    }
  })
})()
