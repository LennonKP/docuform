export type FieldType =
    | 'text'
    | 'number'
    | 'date'
    | 'select'
    | 'email'
    | 'phone'
    | 'currency'


export interface FieldTypeConfig {
    type: FieldType
    label: string
    icon: string
    color: string
    description: string
}

export const FIELD_TYPE_CONFIGS: Record<FieldType, FieldTypeConfig> = {
    text: {
        type: 'text',
        label: 'Texto',
        icon: 'Type',
        color: 'blue',
        description: 'Campo de texto livre',
    },
    number: {
        type: 'number',
        label: 'Número',
        icon: 'Hash',
        color: 'green',
        description: 'Campo numérico',
    },
    date: {
        type: 'date',
        label: 'Data',
        icon: 'Calendar',
        color: 'purple',
        description: 'Seletor de data',
    },
    select: {
        type: 'select',
        label: 'Seleção',
        icon: 'ChevronDown',
        color: 'orange',
        description: 'Lista de opções',
    },
    email: {
        type: 'email',
        label: 'E-mail',
        icon: 'Mail',
        color: 'cyan',
        description: 'Endereço de e-mail',
    },
    phone: {
        type: 'phone',
        label: 'Telefone',
        icon: 'Phone',
        color: 'yellow',
        description: 'Número de telefone',
    },
    currency: {
        type: 'currency',
        label: 'Moeda',
        icon: 'DollarSign',
        color: 'emerald',
        description: 'Valor monetário',
    },
}

export interface DynamicField {
    id: string
    name: string
    fieldType: FieldType
    required: boolean
    placeholder?: string
    options?: string[]
    defaultValue?: string
}

export interface DocumentTemplate {
    id: string
    name: string
    content: unknown
    fields: DynamicField[]
    createdAt: Date
    updatedAt: Date
}


export interface FilledDocument {
    templateId: string
    values: Record<string, unknown>
    generatedHtml: string
    generatedText: string
    filledAt: Date
}
export interface FieldValidationResult {
    valid: boolean
    error?: string
}


export function generateFieldId(): string {
    return `field_${Date.now()}_${Math.random().toString(36).substring(2, 9)}`
}

export function getFieldTypeConfig(type: FieldType): FieldTypeConfig {
    return FIELD_TYPE_CONFIGS[type]
}


export function createDynamicField(
    name: string,
    fieldType: FieldType = 'text',
    required = false
): DynamicField {
    return {
        id: generateFieldId(),
        name,
        fieldType,
        required,
        placeholder: '',
        options: fieldType === 'select' ? [] : undefined,
        defaultValue: '',
    }
}
