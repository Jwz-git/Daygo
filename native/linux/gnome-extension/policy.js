// Pure policy: never capture pixels with an unenforceable exclusion list.
export function capturePolicy({active, locked, primary, focusedID, blocked}) {
    if (!active || locked)
        return 'permission_denied';
    if (!primary)
        return 'no_display';
    if (blocked.length && focusedID && blocked.includes(focusedID))
        return 'blocked';
    if (blocked.length)
        return 'privacy_unsupported';
    return 'written';
}
