// Derive each side-by-side view from the Markdown matrix, including conditional support.
(function () {
  function comparisonPlugin(hook) {
    hook.doneEach(function () {
      const table = document.querySelector('.workflow-comparison table');
      if (!table || table.parentElement.querySelector('.comparison-views')) return;

      const [feature, sator, ...products] = table.tHead.rows[0].cells;
      const satorName = sator.textContent.trim();
      const rows = Array.from(table.tBodies[0].rows);
      const progress = document.querySelectorAll('.comparison-progress tbody tr');
      const notes = document.querySelectorAll('.comparison-notes li');
      const heading = feature.textContent;
      feature.setAttribute('aria-live', 'polite');
      const views = document.createElement('div');
      views.className = 'comparison-views';
      views.setAttribute('role', 'group');
      views.setAttribute('aria-label', 'Show all features or hide matching entries when comparing with Sator');
      table.setAttribute('aria-label', 'Scaffolder and starter comparison');

      for (const row of rows) {
        row.cells[0].setAttribute('role', 'rowheader');
        for (const cell of Array.from(row.cells).slice(1)) {
          const value = cell.textContent.trim();
          if (value === '✓' || value === '—') {
            cell.dataset.support = value === '✓' ? 'yes' : 'unknown';
            cell.setAttribute('aria-label', value === '✓' ? 'Included' : 'Unconfirmed by the sources below');
          }
        }
      }

      function show(selected) {
        const selectedName = selected ? selected.textContent.trim() : '';
        for (const row of table.rows) {
          for (const product of products) {
            row.cells[product.cellIndex].hidden = selected !== null && selected !== product;
          }
        }
        for (const row of rows) {
          row.hidden = selected !== null &&
            row.cells[sator.cellIndex].textContent.trim() === row.cells[selected.cellIndex].textContent.trim();
        }
        for (const row of progress) {
          const name = row.cells[0].textContent.trim();
          row.hidden = selected !== null && name !== satorName && name !== selectedName;
        }
        for (const note of notes) {
          const lead = note.querySelector('strong');
          note.hidden = selected !== null && (!lead || lead.textContent.trim() !== selectedName);
        }
        const count = rows.filter(row => !row.hidden).length;
        feature.textContent = selected ? count + ' rows shown' : heading;
      }

      for (const product of [null, ...products]) {
        const button = document.createElement('button');
        button.type = 'button';
        button.textContent = product ? 'vs. ' + product.textContent.trim() : 'All features';
        button.setAttribute('aria-pressed', String(!product));
        button.addEventListener('click', function () {
          for (const item of views.children) item.setAttribute('aria-pressed', String(item === button));
          show(product);
        });
        views.append(button);
      }
      table.before(views);
    });
  }

  window.$docsify.plugins = (window.$docsify.plugins || []).concat(comparisonPlugin);
})();
