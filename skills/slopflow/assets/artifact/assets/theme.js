{
  const params = new URLSearchParams(location.search)
  const root = document.documentElement
  root.dataset.theme = params.get("theme") === "neutral" ? "neutral" : "brand"
  if (root.dataset.theme === "brand") {
    const link = document.createElement("link")
    link.rel = "stylesheet"
    link.href = "assets/brand.css"
    document.head.append(link)
  }
  if (params.has("embed") && parent !== window) {
    root.classList.add("embed")
    addEventListener("DOMContentLoaded", () => {
      new ResizeObserver(() => parent.postMessage({ height: document.body.offsetHeight }, location.origin))
        .observe(document.body)
    })
  }
}
