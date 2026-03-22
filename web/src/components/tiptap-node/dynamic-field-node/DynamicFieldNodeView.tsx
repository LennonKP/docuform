import { NodeViewWrapper } from '@tiptap/react'
import type { NodeViewProps } from '@tiptap/react'
import { useState, useCallback } from 'react'
import {
    Type,
    Hash,
    Calendar,
    ChevronDown,
    Mail,
    Phone,
    DollarSign,
    Asterisk,
} from 'lucide-react'
import type { FieldType } from '@/lib/template/template.types'
import { FIELD_TYPE_CONFIGS } from '@/lib/template/template.types'
import DynamicFieldPopover from './DynamicFieldPopover'

/**
 * Get the icon component for a field type
 */
const FIELD_TYPE_ICONS: Record<FieldType, typeof Type> = {
    text: Type,
    number: Hash,
    date: Calendar,
    select: ChevronDown,
    email: Mail,
    phone: Phone,
    currency: DollarSign,
}

/**
 * Get CSS color class for a field type
 */
const FIELD_TYPE_COLORS: Record<FieldType, string> = {
    text: 'dynamic-field--text',
    number: 'dynamic-field--number',
    date: 'dynamic-field--date',
    select: 'dynamic-field--select',
    email: 'dynamic-field--email',
    phone: 'dynamic-field--phone',
    currency: 'dynamic-field--currency',
}

export function DynamicFieldNodeView(props: NodeViewProps) {
    const { node, updateAttributes, selected, deleteNode, editor } = props
    const [isPopoverOpen, setIsPopoverOpen] = useState(false)

    const { id, name, fieldType, required, placeholder, options, defaultValue } =
        node.attrs as {
            id: string
            name: string
            fieldType: FieldType
            required: boolean
            placeholder: string
            options: string[]
            defaultValue: string
        }

    const IconComponent = FIELD_TYPE_ICONS[fieldType] || Type
    const colorClass = FIELD_TYPE_COLORS[fieldType] || 'dynamic-field--text'
    const config = FIELD_TYPE_CONFIGS[fieldType]

    const handleUpdate = useCallback(
        (updates: Record<string, unknown>) => {
            updateAttributes(updates)
        },
        [updateAttributes]
    )

    const handleDelete = useCallback(() => {
        deleteNode()
        setIsPopoverOpen(false)
    }, [deleteNode])

    const handleClick = useCallback(
        (e: React.MouseEvent) => {
            e.preventDefault()
            e.stopPropagation()

            // Only open popover if editor is editable
            if (editor.isEditable) {
                setIsPopoverOpen(true)
            }
        },
        [editor.isEditable]
    )

    return (
        <NodeViewWrapper
            as="span"
            className={`dynamic-field ${colorClass} ${selected ? 'dynamic-field--selected' : ''}`}
            data-field-id={id}
        >
            <DynamicFieldPopover
                open={isPopoverOpen}
                onOpenChange={setIsPopoverOpen}
                fieldId={id}
                name={name}
                fieldType={fieldType}
                required={required}
                placeholder={placeholder}
                options={options}
                defaultValue={defaultValue}
                onUpdate={handleUpdate}
                onDelete={handleDelete}
            >
                <span
                    className="dynamic-field__content"
                    onClick={handleClick}
                    role="button"
                    tabIndex={0}
                    title={`${config?.label || fieldType}: ${name}${required ? ' (obrigatório)' : ''}`}
                >
                    <IconComponent className="dynamic-field__icon" size={14} />
                    <span className="dynamic-field__name">{name}</span>
                    {required && (
                        <Asterisk className="dynamic-field__required" size={10} />
                    )}
                </span>
            </DynamicFieldPopover>
        </NodeViewWrapper>
    )
}

export default DynamicFieldNodeView
