(() => {
  let dragging = null
  let dragHandle = null
  let dragPointerID = null
  let dragOriginalOrder = []
  let keyboardDragging = null
  let keyboardOriginalOrder = []

  function appList() {
    return document.querySelector('#app-form-list')
  }

  function forms(list = appList()) {
    return list ? [...list.querySelectorAll('[data-app-form]')] : []
  }

  function orderedIDs(list = appList()) {
    return forms(list).map((form) => form.dataset.appId)
  }

  function setSaving(saving) {
    const indicator = document.querySelector('#apps-save-indicator')
    if (!indicator) return
    if (saving) {
      indicator.dataset.reorderSaving = ''
    } else {
      delete indicator.dataset.reorderSaving
    }
  }

  function restoreOrder(ids, list = appList()) {
    if (!list) return
    const byID = new Map(forms(list).map((form) => [form.dataset.appId, form]))
    for (const id of ids) {
      const form = byID.get(id)
      if (form) list.append(form)
    }
  }

  function clearDragOver(list = appList()) {
    for (const form of forms(list)) {
      form.classList.remove('is-drag-over')
    }
  }

  function dropTarget(list, clientY) {
    const candidates = forms(list).filter((form) => form !== dragging)
    let closest = null
    let offset = Number.NEGATIVE_INFINITY
    for (const form of candidates) {
      const box = form.getBoundingClientRect()
      const currentOffset = clientY - box.top - box.height / 2
      if (currentOffset < 0 && currentOffset > offset) {
        offset = currentOffset
        closest = form
      }
    }
    return closest
  }

  function moveDraggingForm(clientY) {
    if (!dragging || !(dragging.parentElement instanceof HTMLElement)) return
    const list = dragging.parentElement
    const target = dropTarget(list, clientY)
    clearDragOver(list)
    if (!target) {
      list.append(dragging)
      return
    }
    target.classList.add('is-drag-over')
    list.insertBefore(dragging, target)
  }

  async function persistOrder(originalOrder) {
    setSaving(true)
    try {
      const response = await fetch('/api/apps/order', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ids: orderedIDs() }),
      })
      if (!response.ok) restoreOrder(originalOrder)
    } catch {
      restoreOrder(originalOrder)
    } finally {
      setSaving(false)
    }
  }

  function finishDrag(save) {
    if (!dragging) return
    const form = dragging
    const originalOrder = dragOriginalOrder
    const list = form.parentElement
    if (!save) restoreOrder(originalOrder, list)
    clearDragOver(list)
    form.classList.remove('is-dragging')
    list?.classList.remove('is-reordering')
    dragHandle?.releasePointerCapture(dragPointerID)
    dragging = null
    dragHandle = null
    dragPointerID = null
    dragOriginalOrder = []
    if (save && originalOrder.join(',') !== orderedIDs(list).join(',')) {
      void persistOrder(originalOrder)
    }
  }

  document.addEventListener('pointerdown', (event) => {
    const target = event.target
    if (!(target instanceof Element) || event.button !== 0) return
    const handle = target.closest('[data-app-drag-handle]')
    if (!(handle instanceof HTMLElement)) return
    const form = handle.closest('[data-app-form]')
    const list = form?.parentElement
    if (!(form instanceof HTMLElement) || !(list instanceof HTMLElement)) return

    event.preventDefault()
    dragging = form
    dragHandle = handle
    dragPointerID = event.pointerId
    dragOriginalOrder = orderedIDs(list)
    form.classList.add('is-dragging')
    list.classList.add('is-reordering')
    handle.setPointerCapture(event.pointerId)
  })

  document.addEventListener('pointermove', (event) => {
    if (!dragging || event.pointerId !== dragPointerID) return
    event.preventDefault()
    moveDraggingForm(event.clientY)
  })

  document.addEventListener('pointerup', (event) => {
    if (!dragging || event.pointerId !== dragPointerID) return
    finishDrag(true)
  })

  document.addEventListener('pointercancel', (event) => {
    if (!dragging || event.pointerId !== dragPointerID) return
    finishDrag(false)
  })

  document.addEventListener('keydown', (event) => {
    const target = event.target
    if (!(target instanceof Element)) return
    const handle = target.closest('[data-app-drag-handle]')
    if (!handle) return
    const form = handle.closest('[data-app-form]')
    const list = form?.parentElement
    if (!(form instanceof HTMLElement) || !(list instanceof HTMLElement)) return

    if ((event.key === ' ' || event.key === 'Enter') && !keyboardDragging) {
      event.preventDefault()
      keyboardDragging = form
      keyboardOriginalOrder = orderedIDs(list)
      form.classList.add('is-keyboard-dragging')
      handle.setAttribute('aria-pressed', 'true')
      return
    }
    if ((event.key === ' ' || event.key === 'Enter') && keyboardDragging === form) {
      event.preventDefault()
      const originalOrder = keyboardOriginalOrder
      form.classList.remove('is-keyboard-dragging')
      handle.setAttribute('aria-pressed', 'false')
      keyboardDragging = null
      keyboardOriginalOrder = []
      if (originalOrder.join(',') !== orderedIDs(list).join(',')) {
        void persistOrder(originalOrder)
      }
      return
    }
    if (event.key === 'Escape' && keyboardDragging) {
      event.preventDefault()
      const originalOrder = keyboardOriginalOrder
      const activeHandle = keyboardDragging.querySelector('[data-app-drag-handle]')
      restoreOrder(originalOrder, list)
      keyboardDragging.classList.remove('is-keyboard-dragging')
      activeHandle?.setAttribute('aria-pressed', 'false')
      keyboardDragging = null
      keyboardOriginalOrder = []
      return
    }
    if (keyboardDragging !== form || (event.key !== 'ArrowUp' && event.key !== 'ArrowDown')) return

    event.preventDefault()
    const currentForms = forms(list)
    const index = currentForms.indexOf(form)
    const nextIndex = event.key === 'ArrowUp' ? index - 1 : index + 1
    if (nextIndex < 0 || nextIndex >= currentForms.length) return
    if (event.key === 'ArrowUp') {
      list.insertBefore(form, currentForms[nextIndex])
    } else {
      list.insertBefore(form, currentForms[nextIndex].nextElementSibling)
    }
  })

  document.addEventListener('htmx:after:swap', (event) => {
    const source = event.target
    const target = event.detail?.ctx?.target
    if (
      !(source instanceof Element) ||
      source.getAttribute('hx-get') !== '/htmx/settings/apps/new' ||
      target?.id !== 'app-form-list'
    ) return

    const container = document.querySelector('#app-forms')
    if (!(container instanceof HTMLElement)) return
    requestAnimationFrame(() => {
      container.scrollTo({ top: container.scrollHeight, behavior: 'smooth' })
    })
  })
})()
