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
import { FileText, ArrowLeft, Eye, EyeOff, Loader2 } from 'lucide-react'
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
  const [downloadError, setDownloadError] = useState('')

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

  const renderDocument = useCallback(
    (values: Record<string, unknown>) => {
      if (!content) return ''
      return generateHTML(generateFilledContent(content, values), [
        StarterKit,
        TextAlign.configure({ types: ['heading', 'paragraph'] }),
        Highlight.configure({ multicolor: true }),
        Typography,
        TextStyle,
        FontFamily,
      ])
    },
    [content]
  )

  const handleValuesChange = useCallback(
    (values: Record<string, unknown>) => setGeneratedHtml(renderDocument(values)),
    [renderDocument]
  )

  const handleSubmit = useCallback(
    async (values: Record<string, unknown>) => {
      if (!content || !template) return
      setDownloadError('')
      try {
        const blob = await documentsApi.generatePdfGotenberg({
          title: template.name,
          html: renderDocument(values),
        })
        const url = URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `${template.name}.pdf`
        document.body.appendChild(link)
        link.click()
        link.remove()
        window.setTimeout(() => URL.revokeObjectURL(url), 1000)
      } catch {
        setDownloadError('Não foi possível gerar o PDF. Tente novamente.')
      }
    },
    [content, template, renderDocument]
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
          Voltar aos modelos
        </Button>
      </div>
    )
  }

  return (
    <div className="flex flex-col h-screen bg-muted">
      {/* Header */}
      <header className="flex items-center justify-between gap-2 px-3 py-3 sm:px-6 border-b border-border bg-card">
        <div className="flex items-center gap-3">
          <Button variant="ghost" aria-label="Voltar aos modelos" onClick={() => navigate({ to: '/dashboard' })}>
            <ArrowLeft size={16} />
          </Button>
          <FileText size={24} />
          <h1 className="min-w-0 break-words text-base sm:text-xl font-semibold m-0">{template.name}</h1>
        </div>
        <div className="flex gap-3">
          <Button
            variant="outline"
            onClick={() => setShowPreview(!showPreview)}
          >
            {showPreview ? <EyeOff size={16} /> : <Eye size={16} />}
            {showPreview ? 'Ocultar prévia' : 'Mostrar prévia'}
          </Button>
        </div>
      </header>

      {/* Main Content */}
      <div className="flex flex-1 overflow-y-auto flex-col lg:flex-row">
        {/* Form */}
        <div className="w-full lg:flex-1 lg:max-w-[600px] lg:overflow-auto p-4 sm:p-8 bg-background border-r border-border">
          <div className="mb-6">
            <h2 className="text-xl font-semibold mb-2">Preencha os campos</h2>
            <p className="text-muted-foreground">
              Complete o formulário abaixo para gerar o documento final.
            </p>
          </div>
          <div>
            <DynamicFormGenerator
              fields={fields}
              key={template.id}
              onSubmit={handleSubmit}
              onValuesChange={handleValuesChange}
              submitText="Baixar PDF"
            />
            {downloadError && (
              <p role="alert" className="mt-3 text-sm text-destructive">{downloadError}</p>
            )}
          </div>
        </div>

        {/* Preview */}
        {showPreview && (
          <div className="flex flex-1 flex-col lg:overflow-hidden min-h-[400px]">
            <div className="flex items-center justify-between px-6 py-3 border-b border-border bg-card">
              <h3 className="text-sm font-semibold m-0">Prévia do documento</h3>
            </div>
            <div className="flex-1 overflow-auto p-8 flex justify-center">
              <div
                className="w-full max-w-4xl min-h-full p-6 sm:p-12 bg-white dark:bg-card shadow rounded font-serif leading-relaxed [&_h1]:text-center [&_h1]:mb-8 [&_h1]:text-2xl [&_h2]:mt-6 [&_h2]:text-lg [&_p]:my-4 [&_p]:text-justify"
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
