import { RuleTester } from 'eslint'
import tseslint from 'typescript-eslint'
import { describe, it } from 'vitest'
import { noArbitrarySize } from './noArbitrarySize.js'

RuleTester.describe = describe
RuleTester.it = it
RuleTester.itOnly = it.only

const tester = new RuleTester({
  languageOptions: { parser: tseslint.parser, parserOptions: { ecmaFeatures: { jsx: true } } },
})
const arbitrary = [{ messageId: 'arbitrary' }]

tester.run('no-arbitrary-size', noArbitrarySize, {
  valid: [
    '<p className="text-caption text-fg-muted" />',
    '<div className="rounded-card bg-surface" />',
    '<div className="rounded-t-panel rounded" />',
    'cn("text-body", open && "rounded-control")',
    // One-off dimensions are not sizes of the scale.
    '<div className="size-[18px] max-w-[640px] w-[calc(100%-2rem)]" />',
    // A colour or a variable in brackets is not a size.
    '<p className="text-[var(--danger)] text-[#fff]" />',
  ],
  invalid: [
    { code: '<p className="text-[12.5px] text-fg-muted" />', errors: arbitrary },
    { code: '<div className="bg-surface rounded-[14px]" />', errors: arbitrary },
    { code: '<div className="rounded-t-[10px]" />', errors: arbitrary },
    { code: 'cn("px-3", "text-[0.8rem]")', errors: arbitrary },
    { code: 'const c = `flex ${open ? "x" : "y"} rounded-[8px]`', errors: arbitrary },
    { code: '<div className="hover:rounded-[6px]" />', errors: arbitrary },
  ],
})
