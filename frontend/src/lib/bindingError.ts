const BINDING_ERROR_PATTERN = /daygo:([a-z_]+):/

/**
 * Extract the stable error code from a Wails binding error
 * ("daygo:<code>: <sanitized message>"). Never returns raw diagnostic text.
 */
export function parseBindingErrorCode(cause: unknown): string | null {
  const text =
    typeof cause === 'string'
      ? cause
      : cause instanceof Error
        ? cause.message
        : typeof cause === 'object' &&
            cause !== null &&
            'message' in cause &&
            typeof (cause as { message: unknown }).message === 'string'
          ? (cause as { message: string }).message
          : ''
  return BINDING_ERROR_PATTERN.exec(text)?.[1] ?? null
}
