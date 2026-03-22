import { mergeAttributes, Node } from '@tiptap/core'
import { ReactNodeViewRenderer } from '@tiptap/react'
import type { FieldType } from '@/lib/template/template.types'
import DynamicFieldNodeView from './DynamicFieldNodeView'

export interface DynamicFieldOptions {
    HTMLAttributes: Record<string, unknown>
}

declare module '@tiptap/core' {
    interface Commands<ReturnType> {
        dynamicField: {

            insertDynamicField: (attrs: {
                id: string
                name: string
                fieldType: FieldType
                required?: boolean
                placeholder?: string
                options?: string[]
                defaultValue?: string
            }) => ReturnType

            updateDynamicField: (
                id: string,
                attrs: Partial<{
                    name: string
                    fieldType: FieldType
                    required: boolean
                    placeholder: string
                    options: string[]
                    defaultValue: string
                }>
            ) => ReturnType

            deleteDynamicField: (id: string) => ReturnType
        }
    }
}

export const DynamicFieldNode = Node.create<DynamicFieldOptions>({
    name: 'dynamicField',

    group: 'inline',

    inline: true,

    atom: true,

    selectable: true,

    draggable: true,

    addOptions() {
        return {
            HTMLAttributes: {},
        }
    },

    addAttributes() {
        return {
            id: {
                default: null,
                parseHTML: (element) => element.getAttribute('data-field-id'),
                renderHTML: (attributes) => ({
                    'data-field-id': attributes.id,
                }),
            },
            name: {
                default: 'Campo',
                parseHTML: (element) => element.getAttribute('data-field-name'),
                renderHTML: (attributes) => ({
                    'data-field-name': attributes.name,
                }),
            },
            fieldType: {
                default: 'text' as FieldType,
                parseHTML: (element) =>
                    (element.getAttribute('data-field-type') as FieldType) || 'text',
                renderHTML: (attributes) => ({
                    'data-field-type': attributes.fieldType,
                }),
            },
            required: {
                default: false,
                parseHTML: (element) => element.getAttribute('data-required') === 'true',
                renderHTML: (attributes) => ({
                    'data-required': attributes.required ? 'true' : 'false',
                }),
            },
            placeholder: {
                default: '',
                parseHTML: (element) => element.getAttribute('data-placeholder') || '',
                renderHTML: (attributes) => ({
                    'data-placeholder': attributes.placeholder || '',
                }),
            },
            options: {
                default: [],
                parseHTML: (element) => {
                    const optionsStr = element.getAttribute('data-options')
                    return optionsStr ? JSON.parse(optionsStr) : []
                },
                renderHTML: (attributes) => ({
                    'data-options': JSON.stringify(attributes.options || []),
                }),
            },
            defaultValue: {
                default: '',
                parseHTML: (element) => element.getAttribute('data-default-value') || '',
                renderHTML: (attributes) => ({
                    'data-default-value': attributes.defaultValue || '',
                }),
            },
        }
    },

    parseHTML() {
        return [
            {
                tag: 'span[data-dynamic-field]',
            },
        ]
    },

    renderHTML({ HTMLAttributes }) {
        return [
            'span',
            mergeAttributes(this.options.HTMLAttributes, HTMLAttributes, {
                'data-dynamic-field': 'true',
                class: 'dynamic-field-node',
            }),
        ]
    },

    addNodeView() {
        return ReactNodeViewRenderer(DynamicFieldNodeView)
    },

    addCommands() {
        return {
            insertDynamicField:
                (attrs) =>
                    ({ commands }) => {
                        return commands.insertContent({
                            type: this.name,
                            attrs,
                        })
                    },

            updateDynamicField:
                (id, attrs) =>
                    ({ state, tr, dispatch }) => {
                        let found = false

                        state.doc.descendants((node, pos) => {
                            if (node.type.name === this.name && node.attrs.id === id) {
                                if (dispatch) {
                                    tr.setNodeMarkup(pos, undefined, {
                                        ...node.attrs,
                                        ...attrs,
                                    })
                                }
                                found = true
                                return false
                            }
                            return true
                        })

                        if (found && dispatch) {
                            dispatch(tr)
                        }

                        return found
                    },

            deleteDynamicField:
                (id) =>
                    ({ state, tr, dispatch }) => {
                        let found = false

                        state.doc.descendants((node, pos) => {
                            if (node.type.name === this.name && node.attrs.id === id) {
                                if (dispatch) {
                                    tr.delete(pos, pos + node.nodeSize)
                                }
                                found = true
                                return false
                            }
                            return true
                        })

                        if (found && dispatch) {
                            dispatch(tr)
                        }

                        return found
                    },
        }
    },

    addKeyboardShortcuts() {
        return {
            // Delete the dynamic field when backspace is pressed and it's selected
            Backspace: () => {
                const { selection } = this.editor.state
                const { $from } = selection

                // Check if we're right after a dynamic field
                if ($from.nodeBefore?.type.name === this.name) {
                    return this.editor.commands.deleteRange({
                        from: $from.pos - $from.nodeBefore.nodeSize,
                        to: $from.pos,
                    })
                }

                return false
            },
        }
    },
})

export default DynamicFieldNode
