document.addEventListener('click', async (event) => {
  const button = event.target.closest('[data-copy-value]')
  if (!button) return

  try {
    await navigator.clipboard.writeText(button.dataset.copyValue)
    window.toast.success('Public key copied')
  } catch {
    window.toast.error('Could not copy public key')
  }
})
