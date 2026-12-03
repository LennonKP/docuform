/**
 * Dynamic Form Generator Component
 * Generates a form from a list of dynamic fields
 */

import { useForm } from '@tanstack/react-form'
import type { DynamicField } from '@/lib/template/template.types'
import { validateFieldValue } from '@/lib/template/template.utils'
import { FormFieldComponents } from './form-field-components'
import { Button } from '@/components/ui/button'
import { useRef, useEffect } from 'react'

interface DynamicFormGeneratorProps {
    fields: DynamicField[]
    initialValues?: Record<string, unknown>
    onSubmit: (values: Record<string, unknown>) => void | Promise<void>
    onValuesChange?: (values: Record<string, unknown>) => void
    submitText?: string
    showSubmitButton?: boolean
    className?: string
}


function getDefaultValues(fields: DynamicField[]): Record<string, unknown> {
    return Object.fromEntries(fields.map((field) => [field.id, field.defaultValue ?? '']))
}


function FormValuesWatcher({
    values,
    previousValuesRef,
    onChange,
}: {
    values: Record<string, unknown>
    previousValuesRef: React.RefObject<string>
    onChange?: (values: Record<string, unknown>) => void
}) {
    useEffect(() => {
        if (onChange) {
            const valuesString = JSON.stringify(values)
            if (valuesString !== previousValuesRef.current) {
                previousValuesRef.current = valuesString
                onChange(values)
            }
        }
    }, [values, onChange, previousValuesRef])

    return null
}

export function DynamicFormGenerator({
    fields,
    initialValues,
    onSubmit,
    onValuesChange,
    submitText = 'Gerar Documento',
    showSubmitButton = true,
    className = '',
}: DynamicFormGeneratorProps) {
    const previousValuesRef = useRef<string>('')

    const form = useForm({
        defaultValues: {
            ...getDefaultValues(fields),
            ...initialValues,
        },
        onSubmit: async ({ value }) => {
            await onSubmit(value)
        },
    })

    return (
        <>
            {/* Subscribe to form values for live preview */}
            <form.Subscribe selector={(state) => state.values}>
                {(values) => (
                    <FormValuesWatcher
                        values={values}
                        previousValuesRef={previousValuesRef}
                        onChange={onValuesChange}
                    />
                )}
            </form.Subscribe>

            <form
                onSubmit={(e) => {
                    e.preventDefault()
                    e.stopPropagation()
                    form.handleSubmit()
                }}
                className={`space-y-6 ${className}`}
            >
                {fields.length === 0 && (
                    <p className="text-muted-foreground">
                        Este modelo está pronto para gerar um PDF.
                    </p>
                )}
                {fields.map((field) => {
                    const FieldComponent = FormFieldComponents[field.fieldType]

                    return (
                        <form.Field
                            key={field.id}
                            name={field.id}
                            validators={{
                                onSubmit: ({ value }) => {
                                    const result = validateFieldValue(field, value)
                                    return result.valid ? undefined : result.error
                                },
                            }}
                        >
                            {(formField) => (
                                <FieldComponent field={field} formField={formField} />
                            )}
                        </form.Field>
                    )
                })}

                {showSubmitButton && (
                    <div className="flex justify-end pt-4">
                        <form.Subscribe
                            selector={(state) => [state.canSubmit, state.isSubmitting]}
                        >
                            {([canSubmit, isSubmitting]) => (
                                <Button
                                    type="submit"
                                    disabled={!canSubmit || (isSubmitting as boolean)}
                                    size="lg"
                                >
                                    {isSubmitting ? 'Processando...' : submitText}
                                </Button>
                            )}
                        </form.Subscribe>
                    </div>
                )}
            </form>
        </>
    )
}

export default DynamicFormGenerator
