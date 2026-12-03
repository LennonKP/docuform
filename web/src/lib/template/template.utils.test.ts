import { describe, expect, it } from 'vitest'
import type { JSONContent } from '@tiptap/core'
import { formatFieldValue, generateFilledContent } from './template.utils'

describe('document fields', () => {
  it('preserves the selected calendar date', () => {
    expect(formatFieldValue('2026-12-02', 'date')).toBe('02/12/2026')
  })

  it('replaces field nodes without mutating the template', () => {
    const field = {
      type: 'dynamicField',
      attrs: { id: 'client', name: 'Cliente', fieldType: 'text' },
    }
    const template: JSONContent = {
      type: 'doc',
      content: [{ type: 'paragraph', content: [field] }],
    }

    expect(generateFilledContent(template, { client: 'Café Aurora' }).content?.[0].content)
      .toEqual([{ type: 'text', text: 'Café Aurora' }])
    expect(template.content?.[0].content).toEqual([field])
  })
})
