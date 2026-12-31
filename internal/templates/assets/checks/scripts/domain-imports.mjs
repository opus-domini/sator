// The override in .oxlintrc.json selects the domains. Check syntax only.
const ambiguous = /[%\\\p{Control}\p{Line_Separator}\p{Paragraph_Separator}]/u;

function isLocal(source) {
  let value;
  if (source?.type === 'Literal') {
    value = source.value;
  } else if (source?.type === 'TemplateLiteral' && source.expressions.length === 0) {
    value = source.quasis[0].value.cooked;
  }
  // Reject ambiguous spellings instead of resolving paths or decoding URLs.
  return typeof value === 'string' &&
    value.startsWith('./') &&
    !ambiguous.test(value) &&
    !value.trimEnd().split(/[/?#]/).includes('..');
}

function create(context) {
  function check(node) {
    if (node.type === 'ExportNamedDeclaration' && node.source === null) return;
    if (isLocal(node.source)) return;
    context.report({
      node: node.source ?? node,
      message: 'Use a literal ./ path inside the domain or pass data in from the caller.',
    });
  }

  return {
    ImportDeclaration: check,
    ExportAllDeclaration: check,
    ExportNamedDeclaration: check,
    ImportExpression: check,
    TSImportType: check,
  };
}

export default {
  meta: { name: 'domain' },
  rules: { 'local-imports': { create } },
};
