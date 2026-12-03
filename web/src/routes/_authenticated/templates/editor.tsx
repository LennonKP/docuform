import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useCallback, useEffect, useState } from 'react'
import { EditorContent, EditorContext, useEditor } from '@tiptap/react'
import {  generateHTML } from '@tiptap/core'
import { StarterKit } from '@tiptap/starter-kit'
import { TextAlign } from '@tiptap/extension-text-align'
import { Highlight } from '@tiptap/extension-highlight'
import { Typography } from '@tiptap/extension-typography'
import { Selection } from '@tiptap/extensions'
import { TextStyle } from '@tiptap/extension-text-style'
import FontFamily from '@tiptap/extension-font-family'
import { ArrowLeft, Eye, FileText, Loader2, Plus, Save } from 'lucide-react'
import type {JSONContent} from '@tiptap/core';

// Tiptap Extensions

// Custom Extensions
import type { DynamicField } from '@/lib/template/template.types'
import { DynamicFieldNode } from '@/components/tiptap-node/dynamic-field-node'
import { HorizontalRule } from '@/components/tiptap-node/horizontal-rule-node/horizontal-rule-node-extension'

// UI Components
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Toolbar,
  ToolbarGroup,
  ToolbarSeparator,
} from '@/components/tiptap-ui-primitive/toolbar'
import { Spacer } from '@/components/tiptap-ui-primitive/spacer'

// Tiptap UI
import { HeadingDropdownMenu } from '@/components/tiptap-ui/heading-dropdown-menu'
import { ListDropdownMenu } from '@/components/tiptap-ui/list-dropdown-menu'
import { MarkButton } from '@/components/tiptap-ui/mark-button'
import { TextAlignButton } from '@/components/tiptap-ui/text-align-button'
import { UndoRedoButton } from '@/components/tiptap-ui/undo-redo-button'
import { DynamicFieldButton } from '@/components/tiptap-ui/dynamic-field-button'
import { FontFamilyDropdown } from '@/components/tiptap-ui/font-family-dropdown'

// Icons

// Utils & Hooks
import { extractFieldsFromContent } from '@/lib/template/template.utils'
import { FIELD_TYPE_CONFIGS } from '@/lib/template/template.types'
import { useAccountAccess } from '@/hooks/use-account-access'
import { useCreateTemplate, useTemplate, useUpdateTemplate } from '@/hooks/use-templates'

// Styles
import '@/components/tiptap-templates/simple/simple-editor.scss'
import '@/components/tiptap-node/dynamic-field-node/dynamic-field-node.scss'
import '@/components/tiptap-ui/dynamic-field-button/dynamic-field-button.scss'
import '@/components/tiptap-node/blockquote-node/blockquote-node.scss'
import '@/components/tiptap-node/code-block-node/code-block-node.scss'
import '@/components/tiptap-node/horizontal-rule-node/horizontal-rule-node.scss'
import '@/components/tiptap-node/list-node/list-node.scss'
import '@/components/tiptap-node/heading-node/heading-node.scss'
import '@/components/tiptap-node/paragraph-node/paragraph-node.scss'

export const Route = createFileRoute('/_authenticated/templates/editor')({
  validateSearch: (search: Record<string, unknown>): { id?: string } => {
    return { id: search.id as string | undefined }
  },
  component: TemplateEditorPage,
})

const DEFAULT_CONTENT: JSONContent = {
  type: 'doc',
  content: [
    {
      type: 'heading',
      attrs: { level: 1 },
      content: [{ type: 'text', text: 'Novo Documento' }],
    },
    {
      type: 'paragraph',
      content: [{ type: 'text', text: 'Comece a escrever seu template aqui...' }],
    },
  ],
}

function TemplateEditorPage() {
  const navigate = useNavigate()
  const { data: access } = useAccountAccess()
  const canWrite = access?.permissions.write === true
  const { id } = Route.useSearch()

  const [templateName, setTemplateName] = useState('Novo Template')
  const [fields, setFields] = useState<Array<DynamicField>>([])
  const [isSaving, setIsSaving] = useState(false)
  const [previewHTML, setPreviewHTML] = useState<string | null>(null)

  const { data: existingTemplate, isLoading: isLoadingTemplate } = useTemplate(id ?? '')
  const createTemplateMutation = useCreateTemplate()
  const updateTemplateMutation = useUpdateTemplate()

  const editor = useEditor({
    immediatelyRender: false,
    editorProps: {
      attributes: {
        autocomplete: 'off',
        autocorrect: 'off',
        autocapitalize: 'off',
        'aria-label': 'Editor de template de documento',
        class: 'simple-editor template-editor',
      },
    },
    extensions: [
      StarterKit.configure({
        horizontalRule: false,
      }),
      HorizontalRule,
      TextAlign.configure({ types: ['heading', 'paragraph'] }),
      Highlight.configure({ multicolor: true }),
      Typography,
      Selection,
      DynamicFieldNode,
      TextStyle,
      FontFamily,
    ],
    content: DEFAULT_CONTENT,
    onUpdate: ({ editor: currentEditor }) => {
      const json = currentEditor.getJSON()
      const extractedFields = extractFieldsFromContent(json)
      setFields(extractedFields)
    },
  })

  useEffect(() => { editor?.setEditable(canWrite) }, [editor, canWrite])

  // Load existing template
  useEffect(() => {
    if (existingTemplate && editor) {
      setTemplateName(existingTemplate.name)
      try {
        const content = JSON.parse(existingTemplate.json) as JSONContent
        editor.commands.setContent(content)
        const extractedFields = extractFieldsFromContent(content)
        setFields(extractedFields)
      } catch (e) {
        console.error('Failed to parse template JSON:', e)
      }
    }
  }, [existingTemplate, editor])

  // Extract fields on initial load
  useEffect(() => {
    if (editor && !id) {
      const json = editor.getJSON()
      const extractedFields = extractFieldsFromContent(json)
      setFields(extractedFields)
    }
  }, [editor, id])

  const handleSaveTemplate = useCallback(async () => {
    if (!editor || !canWrite) return
    setIsSaving(true)

    try {
      const json = editor.getJSON()
      const html = generateHTML(json, [
        StarterKit,
        TextAlign.configure({ types: ['heading', 'paragraph'] }),
        Highlight.configure({ multicolor: true }),
        Typography,
        DynamicFieldNode,
        TextStyle,
        FontFamily,
      ])

      const data = {
        name: templateName,
        html,
        json: JSON.stringify(json),
      }

      if (id) {
        await updateTemplateMutation.mutateAsync({ id, data })
      } else {
        const result = await createTemplateMutation.mutateAsync(data)
        if (result) {
          navigate({ to: '/templates/editor', search: { id: result.id } })
        }
      }
    } catch (error) {
      console.error('Failed to save template:', error)
      alert('Erro ao salvar template')
    } finally {
      setIsSaving(false)
    }
  }, [editor, canWrite, templateName, id, createTemplateMutation, updateTemplateMutation, navigate])

  const handlePreview = useCallback(() => {
    if (!editor) return
    const json = editor.getJSON()
    setPreviewHTML(generateHTML(json, [
      StarterKit,
      TextAlign.configure({ types: ['heading', 'paragraph'] }),
      Highlight.configure({ multicolor: true }),
      Typography,
      DynamicFieldNode,
      TextStyle,
      FontFamily,
    ]))
  }, [editor])

  if (isLoadingTemplate && id) {
    return (
      <div className="flex items-center justify-center h-screen">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    )
  }

  return (
    <div className="flex flex-col h-screen bg-background">
      {/* Header */}
      <header className="flex items-center justify-between px-6 py-4 border-b border-border bg-card">
        <div className="flex items-center gap-3">
          <Button variant="ghost" size="icon" onClick={() => navigate({ to: '/dashboard' })}>
            <ArrowLeft size={18} />
          </Button>
          <FileText size={24} />
          <Input
            disabled={!canWrite}
            value={templateName}
            onChange={(e) => setTemplateName(e.target.value)}
            className="text-lg font-semibold w-[300px] border-none bg-transparent focus:border focus:border-input focus:bg-background"
            placeholder="Nome do template"
          />
        </div>
        <div className="flex gap-3">
          <Button variant="outline" onClick={handlePreview}>
            <Eye size={16} />
            Preview
          </Button>
          <Button onClick={handleSaveTemplate} disabled={isSaving || !canWrite}>
            {isSaving ? <Loader2 size={16} className="animate-spin" /> : <Save size={16} />}
            {id ? 'Salvar' : 'Criar Template'}
          </Button>
        </div>
      </header>

      {/* Main Content */}
      <div className="flex flex-1 overflow-hidden">
        {/* Editor */}
        <div className="flex-1 flex flex-col overflow-hidden">
          <EditorContext.Provider value={{ editor }}>
            <Toolbar className="border-b border-border bg-card px-4 py-2">
              <ToolbarGroup>
                <UndoRedoButton action="undo" />
                <UndoRedoButton action="redo" />
              </ToolbarGroup>

              <ToolbarSeparator />

              <ToolbarGroup>
                {editor && <FontFamilyDropdown editor={editor} />}
                <HeadingDropdownMenu levels={[1, 2, 3, 4]} />
                <ListDropdownMenu types={['bulletList', 'orderedList']} />
              </ToolbarGroup>

              <ToolbarSeparator />

              <ToolbarGroup>
                <MarkButton type="bold" />
                <MarkButton type="italic" />
                <MarkButton type="underline" />
              </ToolbarGroup>

              <ToolbarSeparator />

              <ToolbarGroup>
                <TextAlignButton align="left" />
                <TextAlignButton align="center" />
                <TextAlignButton align="right" />
                <TextAlignButton align="justify" />
              </ToolbarGroup>

              <ToolbarSeparator />

              <ToolbarGroup>
                <DynamicFieldButton />
              </ToolbarGroup>

              <Spacer />
            </Toolbar>

            <div className="flex-1 overflow-auto p-8 bg-muted">
              <div className="max-w-4xl mx-auto min-h-full p-12 bg-white dark:bg-card shadow rounded">
                <EditorContent editor={editor} />
              </div>
            </div>
          </EditorContext.Provider>
        </div>

        {/* Fields Sidebar */}
        <aside className="w-[300px] border-l border-border bg-card flex flex-col">
          <div className="flex items-center justify-between p-4 border-b border-border">
            <h3 className="text-sm font-semibold m-0">Campos Dinâmicos</h3>
            <span className="inline-flex items-center justify-center min-w-[24px] h-6 px-2 bg-primary text-primary-foreground rounded-full text-xs font-semibold">
              {fields.length}
            </span>
          </div>

          <div className="flex-1 overflow-auto p-4">
            {fields.length === 0 ? (
              <div className="flex flex-col items-center justify-center text-center py-8 px-4 text-muted-foreground">
                <Plus size={24} />
                <p className="mt-2">Nenhum campo adicionado</p>
                <p className="text-sm mt-1">
                  Use o botão "Campo" na toolbar para adicionar campos dinâmicos ao documento.
                </p>
              </div>
            ) : (
              <ul className="list-none p-0 m-0 flex flex-col gap-2">
                {fields.map((field) => {
                  const config = FIELD_TYPE_CONFIGS[field.fieldType]
                  return (
                    <li
                      key={field.id}
                      className="p-3 rounded-lg border border-border bg-background"
                    >
                      <div className="flex items-center gap-1">
                        <span className="font-medium text-sm">{field.name}</span>
                        {field.required && (
                          <span className="text-destructive font-bold">*</span>
                        )}
                      </div>
                      <div className="text-xs text-muted-foreground mt-1">
                        {config.label}
                      </div>
                    </li>
                  )
                })}
              </ul>
            )}
          </div>

          {fields.length > 0 && id && (
            <div className="p-4 border-t border-border">
              <Button
                variant="outline"
                className="w-full"
                onClick={() => navigate({ to: '/templates/fill', search: { id } })}
              >
                <Eye size={16} />
                Testar Formulário
              </Button>
            </div>
          )}
        </aside>
      </div>

      {previewHTML !== null && (
        <div
          className="fixed inset-0 z-[100] flex items-center justify-center bg-black/60 p-4"
          onClick={() => setPreviewHTML(null)}
        >
          <section
            role="dialog"
            aria-modal="true"
            aria-labelledby="template-preview-title"
            className="flex h-[min(90vh,900px)] w-full max-w-5xl flex-col overflow-hidden rounded-xl bg-background shadow-2xl"
            onClick={(event) => event.stopPropagation()}
          >
            <header className="flex items-center justify-between border-b border-border px-5 py-3">
              <h2 id="template-preview-title" className="m-0 text-lg font-semibold">
                Pré-visualização: {templateName}
              </h2>
              <Button variant="outline" onClick={() => setPreviewHTML(null)}>
                Fechar
              </Button>
            </header>
            <iframe
              title="Pré-visualização do template"
              sandbox=""
              className="min-h-0 flex-1 border-0 bg-white"
              srcDoc={`<!doctype html><html><head><meta charset="utf-8"><style>body{font-family:Arial,sans-serif;max-width:850px;margin:40px auto;padding:0 32px;line-height:1.6;color:#111}h1{text-align:center;margin-bottom:32px}p{margin:16px 0;text-align:justify}img{max-width:100%}</style></head><body>${previewHTML}</body></html>`}
            />
          </section>
        </div>
      )}
    </div>
  )
}

export default TemplateEditorPage
