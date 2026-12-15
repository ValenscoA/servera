import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap, type CompletionContext } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { css } from '@codemirror/lang-css'
import { go } from '@codemirror/lang-go'
import { html } from '@codemirror/lang-html'
import { javascript } from '@codemirror/lang-javascript'
import { json } from '@codemirror/lang-json'
import { markdown } from '@codemirror/lang-markdown'
import { php } from '@codemirror/lang-php'
import { python } from '@codemirror/lang-python'
import { xml } from '@codemirror/lang-xml'
import { yaml } from '@codemirror/lang-yaml'
import { bracketMatching, HighlightStyle, indentOnInput, indentUnit, StreamLanguage, syntaxHighlighting } from '@codemirror/language'
import { toml } from '@codemirror/legacy-modes/mode/toml'
import { highlightSelectionMatches, searchKeymap } from '@codemirror/search'
import { Annotation, EditorState, type Extension } from '@codemirror/state'
import { drawSelection, EditorView, highlightActiveLine, highlightActiveLineGutter, keymap, lineNumbers } from '@codemirror/view'
import { tags as t } from '@lezer/highlight'
import { useEffect, useRef } from 'react'

/**
 * A function's code editor (ADR 0067): CodeMirror 6, loaded with the Code tab only. Colours come
 * from the dashboard's own tokens, so both themes follow; each file keeps its own undo history while
 * the editor stays open.
 */
export function CodeEditor({
  path,
  value,
  onChange,
  onSave,
  variables,
  readOnly,
}: {
  path: string
  value: string
  onChange: (path: string, value: string) => void
  onSave: () => void
  /** The function's variable names, offered after process.env. or os.environ. */
  variables: string[]
  readOnly?: boolean
}) {
  const host = useRef<HTMLDivElement>(null)
  const view = useRef<EditorView | null>(null)
  const states = useRef(new Map<string, EditorState>())
  const current = useRef(path)
  // The latest callbacks and names, read by extensions made once.
  const latest = useRef({ onChange, onSave, variables })
  useEffect(() => {
    latest.current = { onChange, onSave, variables }
  })

  const stateFor = (p: string, doc: string) =>
    EditorState.create({
      doc,
      extensions: [
        language(p),
        base,
        EditorState.readOnly.of(!!readOnly),
        EditorView.updateListener.of((u) => {
          // A change from outside (the saved file shown again) is not an edit.
          if (u.docChanged && !u.transactions.some((tr) => tr.annotation(external))) {
            latest.current.onChange(current.current, u.state.doc.toString())
          }
        }),
        keymap.of([
          {
            key: 'Mod-s',
            preventDefault: true,
            run: () => {
              latest.current.onSave()
              return true
            },
          },
        ]),
        autocompletion({ override: [(ctx: CompletionContext) => envCompletion(ctx, latest.current.variables)] }),
      ],
    })

  useEffect(() => {
    if (!host.current) return
    const v = new EditorView({ parent: host.current, state: stateFor(path, value) })
    view.current = v
    return () => {
      v.destroy()
      view.current = null
    }
    // The editor is made once; files and their contents are swapped in below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // Another file: keep this one's state (its undo history), show the other's.
  useEffect(() => {
    const v = view.current
    if (!v || current.current === path) return
    states.current.set(current.current, v.state)
    current.current = path
    const kept = states.current.get(path)
    v.setState(kept && kept.doc.toString() === value ? kept : stateFor(path, value))
    v.focus()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [path])

  // The file changed from outside the editor (a reload after saving elsewhere): show it.
  useEffect(() => {
    const v = view.current
    if (!v || current.current !== path) return
    if (v.state.doc.toString() !== value) {
      v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: value }, annotations: external.of(true) })
    }
  }, [value, path])

  return <div ref={host} className="h-full min-h-0 overflow-hidden" />
}

/** Marks a change the editor did not make: the file as saved, shown again. */
const external = Annotation.define<boolean>()

function language(path: string): Extension {
  if (/\.(ts|tsx|mts|cts)$/.test(path)) return javascript({ typescript: true, jsx: path.endsWith('x') })
  if (/\.(js|jsx|mjs|cjs)$/.test(path)) return javascript({ jsx: path.endsWith('x') })
  if (path.endsWith('.py')) return [python(), indentUnit.of('    ')]
  if (path.endsWith('.go')) return [go(), indentUnit.of('\t')]
  if (path.endsWith('.php')) return [php(), indentUnit.of('    ')]
  if (path.endsWith('.json')) return json()
  if (/\.ya?ml$/.test(path)) return yaml()
  if (/\.(md|markdown)$/.test(path)) return markdown()
  if (/\.html?$/.test(path)) return html()
  if (path.endsWith('.css')) return css()
  if (/\.(xml|svg)$/.test(path)) return xml()
  if (path.endsWith('.toml')) return StreamLanguage.define(toml)
  return []
}

/** Variable names after process.env., Bun.env., Deno.env.get(" or os.environ. */
function envCompletion(ctx: CompletionContext, names: string[]) {
  const m = ctx.matchBefore(/(?:process\.env\.|Bun\.env\.|Deno\.env\.get\(["']|os\.environ\[["']|os\.environ\.get\(["']|os\.getenv\(["']|os\.Getenv\("|getenv\(["']|\$_ENV\[["'])\w*$/)
  if (!m || names.length === 0) return null
  const word = /\w*$/.exec(m.text)?.[0] ?? ''
  // In the order given (the function's own first), not alphabetical.
  const options = names.map((n, i) => ({ label: n, type: 'variable', boost: Math.max(-99, 99 - i) }))
  return { from: m.to - word.length, options, validFor: /^\w*$/ }
}

const highlight = HighlightStyle.define([
  { tag: [t.keyword, t.controlKeyword, t.moduleKeyword, t.operatorKeyword, t.definitionKeyword], color: 'var(--syntax-type)' },
  { tag: [t.string, t.special(t.string), t.regexp], color: 'var(--syntax-string)' },
  { tag: [t.number, t.bool, t.null, t.atom], color: 'var(--syntax-number)' },
  { tag: [t.typeName, t.className, t.namespace], color: 'var(--syntax-literal)' },
  { tag: [t.function(t.variableName), t.function(t.propertyName)], color: 'var(--fg)', fontWeight: '500' },
  { tag: [t.comment, t.lineComment, t.blockComment, t.docComment], color: 'var(--fg-subtle)', fontStyle: 'italic' },
  { tag: [t.propertyName, t.attributeName], color: 'var(--fg-muted)' },
  { tag: t.definition(t.propertyName), color: 'var(--syntax-type)' }, // a YAML or TOML key
  { tag: [t.tagName, t.heading], color: 'var(--syntax-literal)', fontWeight: '600' },
  { tag: [t.link, t.url], color: 'var(--syntax-number)', textDecoration: 'underline' },
  { tag: t.emphasis, fontStyle: 'italic' },
  { tag: t.strong, fontWeight: '600' },
  { tag: [t.meta, t.processingInstruction], color: 'var(--fg-subtle)' },
  { tag: [t.punctuation, t.bracket, t.operator], color: 'var(--fg-muted)' },
  { tag: t.invalid, color: 'var(--danger)' },
])

const theme = EditorView.theme({
  '&': { height: '100%', backgroundColor: 'transparent', color: 'var(--fg)', fontSize: '13px' },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.65', overflow: 'auto' },
  '.cm-content': { padding: '12px 0', caretColor: 'var(--fg)' },
  '.cm-line': { padding: '0 16px 0 8px' },
  '.cm-gutters': { backgroundColor: 'transparent', color: 'var(--fg-subtle)', border: 'none', paddingLeft: '8px' },
  '.cm-lineNumbers .cm-gutterElement': { minWidth: '2.5ch', padding: '0 4px 0 0' },
  '.cm-activeLine': { backgroundColor: 'var(--accent-soft)' },
  '.cm-activeLineGutter': { backgroundColor: 'transparent', color: 'var(--fg)' },
  '.cm-cursor, .cm-dropCursor': { borderLeftColor: 'var(--fg)' },
  '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': { backgroundColor: 'var(--change-soft) !important' },
  '.cm-selectionMatch': { backgroundColor: 'var(--accent-soft)' },
  '&.cm-focused .cm-matchingBracket': { backgroundColor: 'var(--accent-soft)', outline: '1px solid var(--border-strong)' },
  '.cm-tooltip': { backgroundColor: 'var(--surface)', border: '1px solid var(--border)', borderRadius: '8px', overflow: 'hidden' },
  '.cm-tooltip-autocomplete > ul > li': { fontFamily: 'var(--font-mono)', padding: '2px 8px' },
  '.cm-tooltip-autocomplete > ul > li[aria-selected]': { backgroundColor: 'var(--accent-soft)', color: 'var(--fg)' },
  '.cm-panels': { backgroundColor: 'var(--surface)', color: 'var(--fg)', borderColor: 'var(--border)' },
  '.cm-searchMatch': { backgroundColor: 'var(--warning-soft)' },
  '.cm-searchMatch.cm-searchMatch-selected': { backgroundColor: 'var(--change-soft)' },
})

const base: Extension = [
  lineNumbers(),
  highlightActiveLineGutter(),
  highlightActiveLine(),
  drawSelection(),
  history(),
  indentOnInput(),
  bracketMatching(),
  closeBrackets(),
  highlightSelectionMatches(),
  indentUnit.of('  '), // after a language's own (Python's four spaces)
  EditorState.tabSize.of(2),
  syntaxHighlighting(highlight),
  theme,
  keymap.of([...closeBracketsKeymap, ...defaultKeymap, ...searchKeymap, ...historyKeymap, ...completionKeymap, indentWithTab]),
]
