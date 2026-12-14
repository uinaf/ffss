const $ = selector => document.querySelector(selector)
const tabs = [...document.querySelectorAll("nav a")]
const views = new Map()
const theme = document.documentElement.dataset.theme

function el(tag, text, className) {
  const element = document.createElement(tag)
  if (text != null) element.textContent = text
  if (className) element.className = className
  return element
}

function reference(node) {
  const text = [node.repo?.split("/").at(-1), node.ref].filter(Boolean).join(" ")
  if (!/^https?:\/\//i.test(node.url)) return el("span", text, "ref")
  const link = el("a", text, "ref")
  link.href = node.url
  return link
}

function jump(hash, text) {
  const link = el("a", text)
  link.href = hash
  return link
}

function renderBoard({ epics, nodes, edges, cap, stall }, questions) {
  const board = $("#board")
  const byID = new Map(nodes.map(node => [node.id, node]))
  const priority = ["blocked", "approval", "decision"]
  const needs = nodes.filter(node => node.need).sort((a, b) =>
    priority.indexOf(a.need.kind) - priority.indexOf(b.need.kind) ||
    Date.parse(a.need.since) - Date.parse(b.need.since))
  const active = nodes.filter(node => !["done", "queued"].includes(node.state))
  const duration = /^(\d+)(h|m)$/.exec(stall || "2h")
  const lanes = new Set(active.map(node => node.epic))
  const summary = [`${nodes.length} items`, `${needs.length} need you`]
  if ($("#phase").dataset.tracking !== undefined) {
    summary.push(`WIP ${lanes.size}${cap ? "/" + cap : ""}`)
  }
  board.append(el("h2", "Board"), el("p", summary.join(" · "), "muted"))

  function row(node, waiting = false) {
    const item = el("div", null, "row")
    const title = el("div")
    if (!waiting) item.id = `board/${encodeURIComponent(node.id)}`
    const question = questions.includes(node)
    const label = waiting ? node.need.question || node.title : node.title
    if (question) title.append(jump(`#decisions/${encodeURIComponent(node.id)}`, label))
    else title.textContent = label
    if (!waiting) {
      const dependencies = edges.filter(edge => edge.to === node.id)
      if (dependencies.length) {
        const after = el("small", "After ")
        dependencies.forEach(({ from }, i) => {
          if (i) after.append(", ")
          after.append(jump(`#board/${encodeURIComponent(from)}`, byID.get(from).ref))
        })
        title.append(after)
      }
      if (node.merged?.length) title.append(el("small", `Merged ${node.merged.join(", ")}`))
      if (node.delivery?.evidence) title.append(el("small", node.delivery.evidence))
    }
    const state = node.need?.kind || node.delivery?.stage || node.state
    item.append(reference(node), title, el("span", state, "badge"))
    return item
  }

  if (needs.length) {
    const list = el("div", null, "card")
    list.append(...needs.map(node => row(node, true)))
    board.append(el("h3", "Waiting on you"), list)
  }
  for (const epic of epics) {
    const group = nodes.filter(node => node.epic === epic.id)
    if (!group.length) continue
    const heading = el("h3", epic.title)
    if (duration && lanes.has(epic.id) && Date.now() - Date.parse(epic.active) >=
        Number(duration[1]) * (duration[2] === "h" ? 3600000 : 60000)) {
      heading.append(el("small", " · stalled"))
    }
    const list = el("div", null, "card")
    list.append(...group.map(node => row(node)))
    board.append(heading, list)
  }
}

function renderDecisions(questions) {
  const panel = $("#decisions")
  const answers = el("textarea")
  answers.readOnly = true
  answers.rows = Math.max(3, questions.length)
  answers.setAttribute("aria-label", "Reply to the planner")
  const copy = el("button", "Copy answers")
  const status = el("small")
  status.setAttribute("role", "status")
  panel.append(el("h2", "Decisions"), el("p", "Choose an option or write your own. Copy the reply back to the planner to record it."))
  const responses = questions.map((node, i) => {
    const { need } = node
    const group = el("fieldset")
    group.id = `decisions/${encodeURIComponent(node.id)}`
    const legend = el("legend")
    legend.append(reference(node))
    group.append(legend, el("h3", need.question))
    for (const option of need.options || []) {
      const label = el("label", null, "option")
      const radio = el("input")
      radio.type = "radio"
      radio.name = `choice-${i}`
      radio.value = option
      label.append(radio, el("span", option))
      if (option === need.recommend) label.append(el("span", "Recommended", "badge"))
      group.append(label)
    }
    const custom = el("input")
    custom.type = "text"
    custom.placeholder = "Your answer"
    custom.setAttribute("aria-label", need.question)
    custom.addEventListener("input", () => {
      const selected = group.querySelector(":checked")
      if (selected) selected.checked = false
    })
    group.addEventListener("input", event => {
      if (event.target !== custom) custom.value = ""
    })
    group.append(custom)
    panel.append(group)
    return () => `${node.id}: ${custom.value.trim() || group.querySelector(":checked")?.value || "(open)"}`
  })
  function update() {
    answers.value = responses.map(read => read()).join("\n")
    status.textContent = ""
  }
  panel.addEventListener("input", update)
  copy.onclick = async () => {
    try {
      await navigator.clipboard.writeText(answers.value)
      status.textContent = " Copied"
    } catch {
      answers.select()
      status.textContent = " Copy the selected text"
    }
  }
  panel.append(answers, copy, status)
  update()
}

function route() {
  const [path, query] = location.hash.slice(1).split("?", 2)
  const key = path.split("/")[0]
  const current = views.get(key) || views.values().next().value
  for (const [name, view] of views) {
    view.hidden = view !== current
    const tab = tabs.find(a => a.hash === "#" + name)
    if (view.hidden) tab.removeAttribute("aria-current")
    else {
      tab.setAttribute("aria-current", "page")
      tab.scrollIntoView({ block: "nearest", inline: "nearest" })
    }
  }
  if (current.tagName === "IFRAME") {
    const src = new URL(current.dataset.src, location.href)
    src.search = query || ""
    src.searchParams.set("theme", theme)
    src.searchParams.set("embed", "1")
    if (current.src !== src.href) current.src = src.href
  }
  const target = document.getElementById(path)
  if (target && current !== target && current.contains(target)) target.scrollIntoView()
  else window.scrollTo(0, 0)
  current.dispatchEvent(new Event("show"))
}

async function start() {
  const response = await fetch("board.json", { cache: "no-store" })
  if (!response.ok) throw Error(`board.json: ${response.status}`)
  const data = await response.json()
  data.nodes ??= []
  data.edges ??= []
  data.epics ??= []
  const { title, nodes, edges, epics } = data
  const ids = new Set(nodes.map(n => n.id))
  if (!title || ids.size !== nodes.length || nodes.some(n => !n.id || !epics.some(e => e.id === n.epic)) ||
      edges.some(e => !ids.has(e.from) || !ids.has(e.to))) throw Error("Check title, IDs, lanes and dependencies in board.json")
  document.title = $("h1").textContent = title
  const questions = nodes.filter(n => n.need?.question)
  if (nodes.length) {
    renderBoard(data, questions)
    $('a[href="#board"]').hidden = false
  }
  if (questions.length) {
    renderDecisions(questions)
    const tab = $('a[href="#decisions"]')
    tab.hidden = false
    tab.querySelector(".badge").textContent = questions.length
  }
  for (const tab of tabs) {
    if (tab.hidden) continue
    const name = tab.hash.slice(1)
    let view = document.getElementById(name)
    if (tab.dataset.src) {
      view = el("iframe")
      view.title = tab.textContent
      view.dataset.src = tab.dataset.src
      $("main").append(view)
    }
    views.set(name, view)
  }
  window.addEventListener("message", event => {
    if (event.origin !== location.origin || !Number.isFinite(event.data?.height)) return
    for (const view of views.values()) {
      if (view.tagName === "IFRAME" && view.contentWindow === event.source && event.data.height > 0) view.style.height = `${event.data.height}px`
    }
  })
  window.addEventListener("hashchange", route)
  $("#error").hidden = true
  route()
}

start().catch(error => {
  $("#error").hidden = false
  $("#error").textContent = error.message
})
