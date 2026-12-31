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

  // The built-in rule handles unbound require calls and import assignments.
  // A local binding, including createRequire(), is still a direct call here.
  function checkBoundRequire({ callee }) {
    while (callee.type.startsWith('TS') && callee.expression) callee = callee.expression;
    if (callee.type !== 'Identifier' || callee.name !== 'require') return;
    const scope = context.sourceCode.getScope(callee);
    const ref = scope.references.find(entry => entry.identifier === callee);
    if (ref?.resolved?.defs.length) {
      context.report({
        node: callee,
        message: 'Avoid direct require calls in the domain. Use a literal ./ import or pass data in.',
      });
    }
  }

  return {
    CallExpression: checkBoundRequire,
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
