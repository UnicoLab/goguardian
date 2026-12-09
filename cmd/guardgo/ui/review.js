(() => {
  const $ = (id) => document.getElementById(id),
    search = $("search"),
    level = $("level"),
    rows = [...document.querySelectorAll(".finding")];
  function filter() {
    let n = 0;
    const q = search.value.toLowerCase().trim();
    for (const row of rows) {
      const yes =
        (level.value === "all" || row.dataset.level === level.value) &&
        row.textContent.toLowerCase().includes(q);
      row.hidden = !yes;
      if (yes) n++;
    }
    $("shown").textContent = n + " of " + rows.length + " findings";
    $("empty-filter").hidden = !!n || !rows.length;
  }
  function select(q, l) {
    search.value = q;
    level.value = l;
    filter();
    search.focus();
  }
  search.oninput = filter;
  level.onchange = filter;
  $("clear").onclick = () => select("", "all");
  for (const b of document.querySelectorAll("[data-filter]"))
    b.onclick = () => select("", b.dataset.filter);
  for (const b of document.querySelectorAll("[data-rule]"))
    b.onclick = () => select(b.dataset.rule, "all");
  $("print").onclick = () => window.print();
  filter();
})();
