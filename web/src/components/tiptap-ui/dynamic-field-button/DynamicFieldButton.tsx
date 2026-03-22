/**
 * Dynamic Field Insert Button for Tiptap Toolbar
 * Provides a dropdown to insert different types of dynamic fields
 */

import { useState } from 'react'
import { useCurrentEditor } from '@tiptap/react'
import * as DropdownMenu from '@radix-ui/react-dropdown-menu'
import {
    Type,
    Hash,
    Calendar,
    ChevronDown,
    Mail,
    Phone,
    DollarSign,
    FormInput,
} from 'lucide-react'
import type { FieldType } from '@/lib/template/template.types'
import { FIELD_TYPE_CONFIGS, generateFieldId } from '@/lib/template/template.types'

const FIELD_TYPE_ICONS: Record<FieldType, typeof Type> = {
    text: Type,
    number: Hash,
    date: Calendar,
    select: ChevronDown,
    email: Mail,
    phone: Phone,
    currency: DollarSign,
}

interface DynamicFieldButtonProps {
    /**
     * Whether to render the dropdown in a portal
     */
    portal?: boolean
}

export function DynamicFieldButton({ portal = true }: DynamicFieldButtonProps) {
    const { editor } = useCurrentEditor()
    const [open, setOpen] = useState(false)

    if (!editor) {
        return null
    }

    const handleInsertField = (fieldType: FieldType) => {
        const config = FIELD_TYPE_CONFIGS[fieldType]

        editor
            .chain()
            .focus()
            .insertDynamicField({
                id: generateFieldId(),
                name: config.label,
                fieldType,
                required: false,
                placeholder: '',
                options: fieldType === 'select' ? ['Opção 1', 'Opção 2'] : [],
                defaultValue: '',
            })
            .run()

        setOpen(false)
    }

    const dropdownContent = (
        <DropdownMenu.Content
            className="dynamic-field-dropdown"
            sideOffset={5}
            align="start"
        >
            <DropdownMenu.Label className="dynamic-field-dropdown__label">
                Inserir Campo Dinâmico
            </DropdownMenu.Label>
            <DropdownMenu.Separator className="dynamic-field-dropdown__separator" />

            {(Object.keys(FIELD_TYPE_CONFIGS) as FieldType[]).map((type) => {
                const config = FIELD_TYPE_CONFIGS[type]
                const Icon = FIELD_TYPE_ICONS[type]

                return (
                    <DropdownMenu.Item
                        key={type}
                        className="dynamic-field-dropdown__item"
                        onSelect={() => handleInsertField(type)}
                    >
                        <Icon size={16} className="dynamic-field-dropdown__icon" />
                        <div className="dynamic-field-dropdown__item-content">
                            <span className="dynamic-field-dropdown__item-label">
                                {config.label}
                            </span>
                            <span className="dynamic-field-dropdown__item-desc">
                                {config.description}
                            </span>
                        </div>
                    </DropdownMenu.Item>
                )
            })}

            <DropdownMenu.Arrow className="dynamic-field-dropdown__arrow" />
        </DropdownMenu.Content>
    )

    return (
        <DropdownMenu.Root open={open} onOpenChange={setOpen}>
            <DropdownMenu.Trigger asChild>
                <button
                    type="button"
                    className="tiptap-button"
                    data-style="ghost"
                    aria-label="Inserir campo dinâmico"
                    title="Inserir campo dinâmico"
                >
                    <FormInput className="tiptap-button-icon" />
                    <span className="tiptap-button-text">Campo</span>
                    <ChevronDown size={12} className="tiptap-button-chevron" />
                </button>
            </DropdownMenu.Trigger>

            {portal ? (
                <DropdownMenu.Portal>{dropdownContent}</DropdownMenu.Portal>
            ) : (
                dropdownContent
            )}
        </DropdownMenu.Root>
    )
}

export default DynamicFieldButton
