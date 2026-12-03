import type { JSONContent } from '@tiptap/core'
import type {
    DynamicField,
    FieldType,
    FieldValidationResult,
} from './template.types'


export function extractFieldsFromContent(content: JSONContent): DynamicField[] {
    const fields: DynamicField[] = []
    const seenIds = new Set<string>()

    function traverse(node: JSONContent) {
        if (node.type === 'dynamicField' && node.attrs) {
            const id = node.attrs.id as string
            if (!seenIds.has(id)) {
                seenIds.add(id)
                fields.push({
                    id,
                    name: (node.attrs.name as string) || 'Campo',
                    fieldType: (node.attrs.fieldType as FieldType) || 'text',
                    required: (node.attrs.required as boolean) || false,
                    placeholder: node.attrs.placeholder as string | undefined,
                    options: node.attrs.options as string[] | undefined,
                    defaultValue: node.attrs.defaultValue as string | undefined,
                })
            }
        }

        if (node.content && Array.isArray(node.content)) {
            for (const child of node.content) {
                traverse(child)
            }
        }
    }

    traverse(content)
    return fields
}


export function generateFilledContent(
    content: JSONContent,
    values: Record<string, unknown>
): JSONContent {
    function processNode(node: JSONContent): JSONContent {
        if (node.type === 'dynamicField' && node.attrs) {
            const fieldId = node.attrs.id as string
            const value = values[fieldId]
            const displayValue = formatFieldValue(
                value,
                node.attrs.fieldType as FieldType
            )

            return {
                type: 'text',
                text: displayValue || `[${node.attrs.name || 'Campo'}]`,
            }
        }

        // Process children recursively
        if (node.content && Array.isArray(node.content)) {
            return {
                ...node,
                content: node.content.map(processNode),
            }
        }

        return node
    }

    return processNode(content)
}

/**
 * Format field value for display based on field type
 */
export function formatFieldValue(
    value: unknown,
    fieldType: FieldType
): string {
    if (value === null || value === undefined || value === '') {
        return ''
    }

    switch (fieldType) {
        case 'currency':
            return new Intl.NumberFormat('pt-BR', {
                style: 'currency',
                currency: 'BRL',
            }).format(Number(value))

        case 'date':
            if (value instanceof Date) {
                return value.toLocaleDateString('pt-BR')
            }
            if (typeof value === 'string') {
                // HTML date inputs represent a calendar date, not a UTC instant.
                if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
                    const [year, month, day] = value.split('-')
                    return `${day}/${month}/${year}`
                }
                return new Date(value).toLocaleDateString('pt-BR')
            }
            return String(value)

        case 'phone':
            // Format Brazilian phone number
            const phone = String(value).replace(/\D/g, '')
            if (phone.length === 11) {
                return phone.replace(/(\d{2})(\d{5})(\d{4})/, '($1) $2-$3')
            }
            if (phone.length === 10) {
                return phone.replace(/(\d{2})(\d{4})(\d{4})/, '($1) $2-$3')
            }
            return String(value)

        case 'number':
            return new Intl.NumberFormat('pt-BR').format(Number(value))

        default:
            return String(value)
    }
}

/**
 * Validate a field value based on its type
 */
export function validateFieldValue(
    field: DynamicField,
    value: unknown
): FieldValidationResult {
    // Check required
    if (field.required && (value === null || value === undefined || value === '')) {
        return { valid: false, error: `${field.name} é obrigatório` }
    }

    // Skip validation for empty optional fields
    if (value === null || value === undefined || value === '') {
        return { valid: true }
    }

    switch (field.fieldType) {
        case 'email': {
            const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
            if (!emailRegex.test(String(value))) {
                return { valid: false, error: 'E-mail inválido' }
            }
            break
        }

        case 'number':
        case 'currency': {
            if (isNaN(Number(value))) {
                return { valid: false, error: 'Valor numérico inválido' }
            }
            break
        }

        case 'phone': {
            const phoneDigits = String(value).replace(/\D/g, '')
            if (phoneDigits.length < 10 || phoneDigits.length > 11) {
                return { valid: false, error: 'Telefone inválido' }
            }
            break
        }

        case 'date': {
            const date = new Date(String(value))
            if (isNaN(date.getTime())) {
                return { valid: false, error: 'Data inválida' }
            }
            break
        }

        case 'select': {
            if (field.options && !field.options.includes(String(value))) {
                return { valid: false, error: 'Opção inválida' }
            }
            break
        }
    }

    return { valid: true }
}

/**
 * Validate all field values for a template
 */
export function validateAllFields(
    fields: DynamicField[],
    values: Record<string, unknown>
): Record<string, FieldValidationResult> {
    const results: Record<string, FieldValidationResult> = {}

    for (const field of fields) {
        results[field.id] = validateFieldValue(field, values[field.id])
    }

    return results
}

/**
 * Check if all field values are valid
 */
export function isFormValid(
    fields: DynamicField[],
    values: Record<string, unknown>
): boolean {
    const results = validateAllFields(fields, values)
    return Object.values(results).every((r) => r.valid)
}
