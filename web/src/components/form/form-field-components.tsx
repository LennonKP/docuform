import type { AnyFieldApi } from '@tanstack/react-form'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import * as ShadcnSelect from '@/components/ui/select'
import type { DynamicField, FieldType } from '@/lib/template/template.types'

interface FieldComponentProps {
    field: DynamicField
    formField: AnyFieldApi
}

function FieldError({ errors }: { errors: Array<string | { message: string }> }) {
    if (!errors || errors.length === 0) return null

    return (
        <div className="text-destructive text-sm mt-1">
            {errors.map((error, i) => (
                <div key={i}>
                    {typeof error === 'string' ? error : error.message}
                </div>
            ))}
        </div>
    )
}

export function TextFormField({ field, formField }: FieldComponentProps) {
    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <Input
                id={field.id}
                type="text"
                value={(formField.state.value as string) || ''}
                onChange={(e) => formField.handleChange(e.target.value)}
                onBlur={formField.handleBlur}
                placeholder={field.placeholder || ''}
            />
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export function NumberFormField({ field, formField }: FieldComponentProps) {
    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <Input
                id={field.id}
                type="number"
                value={(formField.state.value as number) ?? ''}
                onChange={(e) => formField.handleChange(e.target.valueAsNumber || e.target.value)}
                onBlur={formField.handleBlur}
                placeholder={field.placeholder || ''}
            />
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export function DateFormField({ field, formField }: FieldComponentProps) {
    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <Input
                id={field.id}
                type="date"
                value={(formField.state.value as string) || ''}
                onChange={(e) => formField.handleChange(e.target.value)}
                onBlur={formField.handleBlur}
            />
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export function SelectFormField({ field, formField }: FieldComponentProps) {
    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <ShadcnSelect.Select
                value={(formField.state.value as string) || ''}
                onValueChange={(value) => formField.handleChange(value)}
            >
                <ShadcnSelect.SelectTrigger className="w-full">
                    <ShadcnSelect.SelectValue placeholder={field.placeholder || 'Selecione...'} />
                </ShadcnSelect.SelectTrigger>
                <ShadcnSelect.SelectContent>
                    <ShadcnSelect.SelectGroup>
                        {field.options?.map((option) => (
                            <ShadcnSelect.SelectItem key={option} value={option}>
                                {option}
                            </ShadcnSelect.SelectItem>
                        ))}
                    </ShadcnSelect.SelectGroup>
                </ShadcnSelect.SelectContent>
            </ShadcnSelect.Select>
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export function EmailFormField({ field, formField }: FieldComponentProps) {
    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <Input
                id={field.id}
                type="email"
                value={(formField.state.value as string) || ''}
                onChange={(e) => formField.handleChange(e.target.value)}
                onBlur={formField.handleBlur}
                placeholder={field.placeholder || 'email@exemplo.com'}
            />
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export function PhoneFormField({ field, formField }: FieldComponentProps) {
    const formatPhone = (value: string) => {
        const digits = value.replace(/\D/g, '').slice(0, 11)
        if (digits.length <= 2) return digits
        if (digits.length <= 7) return `(${digits.slice(0, 2)}) ${digits.slice(2)}`
        if (digits.length <= 10) return `(${digits.slice(0, 2)}) ${digits.slice(2, 6)}-${digits.slice(6)}`
        return `(${digits.slice(0, 2)}) ${digits.slice(2, 7)}-${digits.slice(7)}`
    }

    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <Input
                id={field.id}
                type="tel"
                value={formatPhone((formField.state.value as string) || '')}
                onChange={(e) => {
                    const digits = e.target.value.replace(/\D/g, '')
                    formField.handleChange(digits)
                }}
                onBlur={formField.handleBlur}
                placeholder={field.placeholder || '(11) 99999-9999'}
            />
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export function CurrencyFormField({ field, formField }: FieldComponentProps) {
    const formatCurrency = (value: number | string): string => {
        if (value === '' || value === null || value === undefined) return ''
        const numValue = typeof value === 'string' ? parseFloat(value) : value
        if (isNaN(numValue)) return ''
        return new Intl.NumberFormat('pt-BR', {
            style: 'currency',
            currency: 'BRL',
        }).format(numValue)
    }

    const parseCurrency = (formatted: string): number => {
        const cleaned = formatted.replace(/[^\d,.-]/g, '').replace(',', '.')
        return parseFloat(cleaned) || 0
    }

    return (
        <div className="space-y-2">
            <Label htmlFor={field.id}>
                {field.name}
                {field.required && <span className="text-destructive ml-1">*</span>}
            </Label>
            <Input
                id={field.id}
                type="text"
                value={formatCurrency(formField.state.value as number)}
                onChange={(e) => {
                    const value = parseCurrency(e.target.value)
                    formField.handleChange(value)
                }}
                onBlur={formField.handleBlur}
                placeholder={field.placeholder || 'R$ 0,00'}
            />
            {formField.state.meta.isTouched && (
                <FieldError errors={formField.state.meta.errors as Array<string>} />
            )}
        </div>
    )
}

export const FormFieldComponents: Record<FieldType, React.ComponentType<FieldComponentProps>> = {
    text: TextFormField,
    number: NumberFormField,
    date: DateFormField,
    select: SelectFormField,
    email: EmailFormField,
    phone: PhoneFormField,
    currency: CurrencyFormField,
}

export function getFormFieldComponent(fieldType: FieldType) {
    return FormFieldComponents[fieldType] || TextFormField
}
