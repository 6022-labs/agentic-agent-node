import { ExternalLink } from "lucide-react"

import { config } from "@/configs/env"

// DocsLink points at a docs page, or one of its sections, instead of explaining rules inline.
export function DocsLink({ page, anchor }: { page: string; anchor?: string }) {
  const url = `${config.docsBaseUrl}/docs/${page}`
  return (
    <a
      href={anchor ? `${url}#${anchor}` : url}
      target="_blank"
      rel="noreferrer"
      className="inline-flex items-center gap-1 underline-offset-4 hover:underline"
    >
      Learn more
      <ExternalLink className="size-3" />
    </a>
  )
}
