import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
const source = await readFile(new URL('../../native/linux/gnome-extension/policy.js', import.meta.url), 'utf8');
const {capturePolicy} = await import(`data:text/javascript,${encodeURIComponent(source)}`);
const base = {active: true, locked: false, primary: true, focusedID: 'public.desktop', blocked: []};
test('only an active unlocked session with no exclusions can return pixels', () => {
    assert.equal(capturePolicy(base), 'written');
    for (const change of [{locked:true}, {active:false}])
        assert.equal(capturePolicy({...base,...change}), 'permission_denied');
    assert.equal(capturePolicy({...base,primary:false}), 'no_display');
});
test('foreground exclusion is redacted; background and unknown identity fail closed', () => {
    assert.equal(capturePolicy({...base,blocked:['public.desktop']}), 'blocked');
    assert.equal(capturePolicy({...base,blocked:['private.desktop']}), 'privacy_unsupported');
    assert.equal(capturePolicy({...base,focusedID:null,blocked:['private.desktop']}), 'privacy_unsupported');
    assert.equal(capturePolicy({...base,locked:true,blocked:['public.desktop']}), 'permission_denied');
});
