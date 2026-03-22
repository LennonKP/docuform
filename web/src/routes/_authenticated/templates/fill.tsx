/**
 * Template Fill Route
 * Form to fill dynamic fields and generate the final document
 */

import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useState, useCallback, useMemo } from 'react'
import { generateHTML, type JSONContent } from '@tiptap/core'
import { StarterKit } from '@tiptap/starter-kit'
import { TextAlign } from '@tiptap/extension-text-align'
import { Highlight } from '@tiptap/extension-highlight'
import { Typography } from '@tiptap/extension-typography'
import { TextStyle } from '@tiptap/extension-text-style'
import FontFamily from '@tiptap/extension-font-family'

// Components
import { DynamicFormGenerator } from '@/components/form/DynamicFormGenerator'
import { Button } from '@/components/ui/button'

// Utils & Hooks
import {
  extractFieldsFromContent,
  generateFilledContent,
} from '@/lib/template/template.utils'
import type { DynamicField } from '@/lib/template/template.types'
import { useTemplate } from '@/hooks/use-templates'

// Icons
import { FileText, ArrowLeft, Download, Eye, EyeOff, Loader2 } from 'lucide-react'
import { documentsApi } from '@/lib/api/templates'

export const Route = createFileRoute('/_authenticated/templates/fill')({
  validateSearch: (search: Record<string, unknown>): { id?: string } => {
    return { id: search.id as string | undefined }
  },
  component: TemplateFillPage,
})

function TemplateFillPage() {
  const navigate = useNavigate()
  const { id } = Route.useSearch()

  const [showPreview, setShowPreview] = useState(true)
  const [generatedHtml, setGeneratedHtml] = useState('')

  const { data: template, isLoading, error } = useTemplate(id ?? '')

  // Parse template content and extract fields
  const { content, fields } = useMemo<{ content: JSONContent | null; fields: DynamicField[] }>(() => {
    if (!template?.json) {
      return { content: null, fields: [] }
    }

    try {
      const parsedContent = JSON.parse(template.json) as JSONContent
      const extractedFields = extractFieldsFromContent(parsedContent)
      return { content: parsedContent, fields: extractedFields }
    } catch {
      return { content: null, fields: [] }
    }
  }, [template])

  // Generate preview HTML when form values change
  const handleValuesChange = useCallback(
    (values: Record<string, unknown>) => {
      if (!content) return

      const filledContent = generateFilledContent(content, values)
      const html = generateHTML(filledContent, [
        StarterKit,
        TextAlign.configure({ types: ['heading', 'paragraph'] }),
        Highlight.configure({ multicolor: true }),
        Typography,
        TextStyle,
        FontFamily,
      ])

      setGeneratedHtml(html)
    },
    [content]
  )

  const handleSubmit = useCallback(
    (values: Record<string, unknown>) => {
      if (!content || !template) return

      console.log('Form submitted with values:', values)

      const filledContent = generateFilledContent(content, values)
      const html = generateHTML(filledContent, [
        StarterKit,
        TextAlign.configure({ types: ['heading', 'paragraph'] }),
        Highlight.configure({ multicolor: true }),
        Typography,
        TextStyle,
        FontFamily,
      ])

      documentsApi.generatePdfGotenberg({
        title: (new Date()).toISOString(),
        html,
      }).then((blob) => {
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = `${template.name}.pdf`
        document.body.appendChild(a)
        a.click()
        a.remove()
        URL.revokeObjectURL(url)
      })
    },
    [content, template]
  )

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-screen bg-muted">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    )
  }

  if (error || !template) {
    return (
      <div className="flex flex-col items-center justify-center h-screen bg-muted gap-4">
        <p className="text-destructive">
          {error ? 'Erro ao carregar template' : 'Template não encontrado'}
        </p>
        <Button variant="outline" onClick={() => navigate({ to: '/dashboard' })}>
          <ArrowLeft size={16} />
          Voltar ao Dashboard
        </Button>
      </div>
    )
  }

  return (
    <div className="flex flex-col h-screen bg-muted">
      {/* Header */}
      <header className="flex items-center justify-between px-6 py-4 border-b border-border bg-card">
        <div className="flex items-center gap-3">
          <Button variant="ghost" onClick={() => navigate({ to: '/dashboard' })}>
            <ArrowLeft size={16} />
          </Button>
          <FileText size={24} />
          <h1 className="text-xl font-semibold m-0">{template.name}</h1>
        </div>
        <div className="flex gap-3">
          <Button
            variant="outline"
            onClick={() => setShowPreview(!showPreview)}
          >
            {showPreview ? <EyeOff size={16} /> : <Eye size={16} />}
            {showPreview ? 'Ocultar Preview' : 'Mostrar Preview'}
          </Button>
        </div>
      </header>

      {/* Main Content */}
      <div className="flex flex-1 overflow-hidden flex-col lg:flex-row">
        {/* Form */}
        <div className="flex-1 max-w-xl lg:max-w-[600px] overflow-auto p-8 bg-background border-r border-border">
          <div className="mb-6">
            <h2 className="text-xl font-semibold mb-2">Preencha os campos</h2>
            <p className="text-muted-foreground">
              Complete o formulário abaixo para gerar o documento final.
            </p>
          </div>
          <div>
            <DynamicFormGenerator
              fields={fields}
              onSubmit={handleSubmit}
              onValuesChange={handleValuesChange}
              submitText="Gerar Documento"
            />
          </div>
        </div>

        {/* Preview */}
        {showPreview && (
          <div className="flex-1 flex flex-col overflow-hidden min-h-[400px]">
            <div className="flex items-center justify-between px-6 py-3 border-b border-border bg-card">
              <h3 className="text-sm font-semibold m-0">Preview do Documento</h3>
              <Button variant="ghost" size="sm">
                <Download size={14} />
              </Button>
            </div>
            <div className="flex-1 overflow-auto p-8 flex justify-center">
              <div
                className="w-full max-w-4xl min-h-full p-12 bg-white dark:bg-card shadow rounded font-serif leading-relaxed [&_h1]:text-center [&_h1]:mb-8 [&_h1]:text-2xl [&_h2]:mt-6 [&_h2]:text-lg [&_p]:my-4 [&_p]:text-justify"
                dangerouslySetInnerHTML={{ __html: generatedHtml }}
              />
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default TemplateFillPage
