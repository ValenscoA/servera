// Text sizes and corner radii come from the scale in src/index.css's @theme (#85; README, "Type and
// corners"): text-caption, rounded-card. This rule reports a class written with a value of its own,
// `text-[12.5px]` or `rounded-t-[10px]`, in any string or template literal, so the sizes do not
// drift apart again. Widths, heights and icon sizes are one-off dimensions and are not checked.

const ARBITRARY = /(?:^|[\s"'`:!])((?:text|rounded(?:-(?:[trblse]|tl|tr|bl|br|ss|se|es|ee))?)-\[[0-9.]+(?:px|rem|em)\])/

/** @type {import('eslint').Rule.RuleModule} */
export const noArbitrarySize = {
  meta: {
    type: 'problem',
    docs: { description: 'Take text sizes and corner radii from the scale in src/index.css' },
    messages: {
      arbitrary: '{{cls}}: use a step of the scale in src/index.css (text-caption, rounded-card…) instead of a value of its own.',
    },
    schema: [],
  },
  create(context) {
    const check = (node, text) => {
      const m = typeof text === 'string' ? ARBITRARY.exec(text) : null
      if (m) context.report({ node, messageId: 'arbitrary', data: { cls: m[1] } })
    }
    return {
      Literal: (node) => check(node, node.value),
      TemplateElement: (node) => check(node, node.value.cooked),
    }
  },
}
