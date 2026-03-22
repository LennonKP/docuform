import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/tiptap-ui-primitive/dropdown-menu/dropdown-menu'
import { Button } from '@/components/tiptap-ui-primitive/button/button'
import { ChevronDown } from 'lucide-react'
import { type Editor } from '@tiptap/react'

interface FontFamilyDropdownProps {
  editor: Editor
}

const FONTS = [
  { name: 'Inter', value: 'Inter, sans-serif', label: 'Inter' },
  { name: 'Outfit', value: 'Outfit, sans-serif', label: 'Outfit' },
  { name: 'Arial', value: 'Arial, sans-serif', label: 'Arial' },
  { name: 'Times New Roman', value: '"Times New Roman", serif', label: 'Times New Roman' },
  { name: 'Courier New', value: '"Courier New", monospace', label: 'Courier New' },
  { name: 'Georgia', value: 'Georgia, serif', label: 'Georgia' },
  { name: 'Verdana', value: 'Verdana, sans-serif', label: 'Verdana' },
]

export function FontFamilyDropdown({ editor }: FontFamilyDropdownProps) {
  const activeFont = FONTS.find((font) => editor.isActive('textStyle', { fontFamily: font.value }))

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          data-state={!!activeFont ? 'on' : 'off'}
          tooltip="Fonte"
          className="w-[140px] justify-between"
          data-style="ghost"
        >
          <span className="truncate">
            {activeFont?.label || 'Fonte'}
          </span>
          <ChevronDown className="ml-2 h-4 w-4" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-[140px]">
        {FONTS.map((font) => (
          <DropdownMenuItem
            key={font.name}
            onClick={() => editor.chain().focus().setFontFamily(font.value).run()}
            className="flex items-center justify-between"
            style={{ fontFamily: font.value }}
          >
            {font.label}
          </DropdownMenuItem>
        ))}
        <DropdownMenuItem
          onClick={() => editor.chain().focus().unsetFontFamily().run()}
          className="flex items-center justify-between text-muted-foreground italic"
        >
          Padrão
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
