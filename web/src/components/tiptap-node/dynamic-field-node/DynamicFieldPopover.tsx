import { useState, useEffect, type ReactNode } from 'react'
import * as Popover from '@radix-ui/react-popover'
import {
    Type,
    Hash,
    Calendar,
    ChevronDown,
    Mail,
    Phone,
    DollarSign,
    Trash2,
    X,
    Plus,
} from 'lucide-react'
import type { FieldType } from '@/lib/template/template.types'
import { FIELD_TYPE_CONFIGS } from '@/lib/template/template.types'

interface DynamicFieldPopoverProps {
    open: boolean
    onOpenChange: (open: boolean) => void
    fieldId: string
    name: string
    fieldType: FieldType
    required: boolean
    placeholder: string
    options: string[]
    defaultValue: string
    onUpdate: (updates: Record<string, unknown>) => void
    onDelete: () => void
    children: ReactNode
}

const FIELD_TYPE_ICONS: Record<FieldType, typeof Type> = {
    text: Type,
    number: Hash,
    date: Calendar,
    select: ChevronDown,
    email: Mail,
    phone: Phone,
    currency: DollarSign,
}

export function DynamicFieldPopover({
    open,
    onOpenChange,
    name,
    fieldType,
    required,
    placeholder,
    options,
    defaultValue,
    onUpdate,
    onDelete,
    children,
}: DynamicFieldPopoverProps) {
    const [localName, setLocalName] = useState(name)
    const [localType, setLocalType] = useState<FieldType>(fieldType)
    const [localRequired, setLocalRequired] = useState(required)
    const [localPlaceholder, setLocalPlaceholder] = useState(placeholder)
    const [localOptions, setLocalOptions] = useState<string[]>(options || [])
    const [localDefaultValue, setLocalDefaultValue] = useState(defaultValue)
    const [newOption, setNewOption] = useState('')

    useEffect(() => {
        setLocalName(name)
        setLocalType(fieldType)
        setLocalRequired(required)
        setLocalPlaceholder(placeholder)
        setLocalOptions(options || [])
        setLocalDefaultValue(defaultValue)
    }, [name, fieldType, required, placeholder, options, defaultValue])

    const handleSave = () => {
        onUpdate({
            name: localName,
            fieldType: localType,
            required: localRequired,
            placeholder: localPlaceholder,
            options: localType === 'select' ? localOptions : [],
            defaultValue: localDefaultValue,
        })
        onOpenChange(false)
    }

    const handleAddOption = () => {
        if (newOption.trim()) {
            setLocalOptions([...localOptions, newOption.trim()])
            setNewOption('')
        }
    }

    const handleRemoveOption = (index: number) => {
        setLocalOptions(localOptions.filter((_, i) => i !== index))
    }

    const handleKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'Enter') {
            e.preventDefault()
            handleAddOption()
        }
    }

    return (
        <Popover.Root open={open} onOpenChange={onOpenChange}>
            <Popover.Trigger asChild>{children}</Popover.Trigger>
            <Popover.Portal>
                <Popover.Content
                    className="dynamic-field-popover bg-popover text-popover-foreground relative z-100"
                    sideOffset={5}
                    collisionPadding={12}
                    align="start"
                >
                    <div className="dynamic-field-popover__header">
                        <h4>Configurar Campo</h4>
                        <Popover.Close className="dynamic-field-popover__close" aria-label="Fechar configurações do campo">
                            <X size={16} />
                        </Popover.Close>
                    </div>

                    <div className="dynamic-field-popover__body">
                        {/* Field Name */}
                        <div className="dynamic-field-popover__field">
                            <label htmlFor="field-name">Nome do Campo</label>
                            <input
                                id="field-name"
                                type="text"
                                value={localName}
                                onChange={(e) => setLocalName(e.target.value)}
                                placeholder="Ex: Nome Completo"
                            />
                        </div>

                        {/* Field Type */}
                        <div className="dynamic-field-popover__field">
                            <label htmlFor="field-type">Tipo</label>
                            <div className="dynamic-field-popover__type-grid">
                                {(Object.keys(FIELD_TYPE_CONFIGS) as FieldType[]).map((type) => {
                                    const config = FIELD_TYPE_CONFIGS[type]
                                    const Icon = FIELD_TYPE_ICONS[type]
                                    return (
                                        <button
                                            key={type}
                                            type="button"
                                            className={`dynamic-field-popover__type-btn ${localType === type ? 'dynamic-field-popover__type-btn--active' : ''
                                                }`}
                                            onClick={() => setLocalType(type)}
                                            title={config.description}
                                        >
                                            <Icon size={16} />
                                            <span>{config.label}</span>
                                        </button>
                                    )
                                })}
                            </div>
                        </div>

                        {/* Required Toggle */}
                        <div className="dynamic-field-popover__field dynamic-field-popover__field--inline">
                            <label htmlFor="field-required">Obrigatório</label>
                            <button
                                id="field-required"
                                type="button"
                                role="switch"
                                aria-checked={localRequired}
                                className={`dynamic-field-popover__switch ${localRequired ? 'dynamic-field-popover__switch--on' : ''
                                    }`}
                                onClick={() => setLocalRequired(!localRequired)}
                            >
                                <span className="dynamic-field-popover__switch-thumb" />
                            </button>
                        </div>

                        {/* Placeholder */}
                        <div className="dynamic-field-popover__field">
                            <label htmlFor="field-placeholder">Placeholder</label>
                            <input
                                id="field-placeholder"
                                type="text"
                                value={localPlaceholder}
                                onChange={(e) => setLocalPlaceholder(e.target.value)}
                                placeholder="Texto de ajuda no formulário"
                            />
                        </div>

                        {/* Options (for select type) */}
                        {localType === 'select' && (
                            <div className="dynamic-field-popover__field">
                                <label>Opções</label>
                                <div className="dynamic-field-popover__options">
                                    {localOptions.map((option, index) => (
                                        <div key={index} className="dynamic-field-popover__option">
                                            <span>{option}</span>
                                            <button
                                                type="button"
                                                onClick={() => handleRemoveOption(index)}
                                                className="dynamic-field-popover__option-remove"
                                            >
                                                <X size={12} />
                                            </button>
                                        </div>
                                    ))}
                                    <div className="dynamic-field-popover__option-add">
                                        <input
                                            type="text"
                                            value={newOption}
                                            onChange={(e) => setNewOption(e.target.value)}
                                            onKeyDown={handleKeyDown}
                                            placeholder="Nova opção"
                                        />
                                        <button type="button" onClick={handleAddOption}>
                                            <Plus size={14} />
                                        </button>
                                    </div>
                                </div>
                            </div>
                        )}

                        {/* Default Value */}
                        <div className="dynamic-field-popover__field">
                            <label htmlFor="field-default">Valor Padrão</label>
                            {localType === 'select' ? (
                                <select
                                    id="field-default"
                                    value={localDefaultValue}
                                    onChange={(e) => setLocalDefaultValue(e.target.value)}
                                >
                                    <option value="">Nenhum</option>
                                    {localOptions.map((option, index) => (
                                        <option key={index} value={option}>
                                            {option}
                                        </option>
                                    ))}
                                </select>
                            ) : (
                                <input
                                    id="field-default"
                                    type={localType === 'number' || localType === 'currency' ? 'number' : 'text'}
                                    value={localDefaultValue}
                                    onChange={(e) => setLocalDefaultValue(e.target.value)}
                                    placeholder="Valor inicial"
                                />
                            )}
                        </div>
                    </div>

                    <div className="dynamic-field-popover__footer">
                        <button
                            type="button"
                            className="dynamic-field-popover__btn dynamic-field-popover__btn--delete"
                            onClick={onDelete}
                        >
                            <Trash2 size={14} />
                            Excluir
                        </button>
                        <button
                            type="button"
                            className="dynamic-field-popover__btn dynamic-field-popover__btn--save"
                            onClick={handleSave}
                        >
                            Salvar
                        </button>
                    </div>

                    <Popover.Arrow className="dynamic-field-popover__arrow" />
                </Popover.Content>
            </Popover.Portal>
        </Popover.Root>
    )
}

export default DynamicFieldPopover
