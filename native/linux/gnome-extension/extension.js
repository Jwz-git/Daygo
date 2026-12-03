import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Shell from 'gi://Shell';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import {capturePolicy} from './policy.js';

const PATH = '/io/github/jwz_git/Daygo/Capture';
const XML = `<node><interface name="io.github.jwz_git.Daygo.Capture1">
<method name="Status"><arg type="s" direction="in"/><arg type="u" direction="out"/><arg type="b" direction="out"/></method>
<method name="Capture"><arg type="s" direction="in"/><arg type="as" direction="in"/><arg type="b" direction="in"/><arg type="s" direction="out"/><arg type="ay" direction="out"/></method>
</interface></node>`;
const MAX_PIXELS = 32 * 1024 * 1024;

export default class DaygoCapture extends Extension {
    enable() {
        this._enabled = true;
        this._busy = false;
        this._generation = 0;
        this._sleeping = false;
        this._resumeAfter = 0;
        this._token = (GLib.uuid_string_random() + GLib.uuid_string_random()).replaceAll('-', '');
        this._tokenFile = Gio.File.new_for_path(GLib.build_filenamev([GLib.get_user_runtime_dir(), 'daygo-capture.token']));
        try {
            this._tokenFile.replace_contents(this._token, null, false,
                Gio.FileCreateFlags.PRIVATE | Gio.FileCreateFlags.REPLACE_DESTINATION, null);
            this._dbus = Gio.DBusExportedObject.wrapJSObject(XML, this);
            this._dbus.export(Gio.DBus.session, PATH);
            this._sessionSignal = Main.sessionMode.connect('updated', () => {
                this._generation++;
                this._resumeAfter = GLib.get_monotonic_time() + 500000;
            });
            this._systemBus = Gio.DBus.system;
            this._sleepSignal = this._systemBus.signal_subscribe(
                'org.freedesktop.login1', 'org.freedesktop.login1.Manager',
                'PrepareForSleep', '/org/freedesktop/login1', null, Gio.DBusSignalFlags.NONE,
                (_connection, _sender, _path, _interface, _signal, parameters) => {
                    [this._sleeping] = parameters.deep_unpack();
                    this._generation++;
                    this._resumeAfter = GLib.get_monotonic_time() + 5000000;
                });
            this._monitorSignal = Main.layoutManager.connect('monitors-changed', () => this._generation++);
        } catch {
            this.disable();
            throw new Error('Daygo capture bridge unavailable');
        }
    }

    disable() {
        this._enabled = false;
        this._generation++;
        if (this._sessionSignal)
            Main.sessionMode.disconnect(this._sessionSignal);
        if (this._monitorSignal)
            Main.layoutManager.disconnect(this._monitorSignal);
        if (this._sleepSignal)
            this._systemBus.signal_unsubscribe(this._sleepSignal);
        this._sleepSignal = 0;
        this._systemBus = null;
        this._sessionSignal = this._monitorSignal = 0;
        this._dbus?.unexport();
        this._dbus = null;
        try { this._tokenFile?.delete(null); } catch { /* already removed */ }
        this._tokenFile = null;
        this._token = null;
    }

    Status(token) {
        return [1, this._enabled && token === this._token];
    }

    _policy(blocked) {
        const focus = global.display.focus_window;
        const app = focus ? Shell.WindowTracker.get_default().get_window_app(focus) : null;
        return capturePolicy({
            active: this._enabled && !Main.sessionMode.isGreeter &&
                (Main.sessionMode.currentMode === 'user' || Main.sessionMode.parentMode === 'user'),
            locked: Main.sessionMode.isLocked || Main.screenShield.locked || this._sleeping ||
                GLib.get_monotonic_time() < this._resumeAfter,
            primary: Boolean(Main.layoutManager.primaryMonitor),
            focusedID: app?.get_id() ?? null,
            blocked,
        });
    }

    async CaptureAsync([token, blocked, cursor], invocation) {
        const reply = (status, data = new Uint8Array()) =>
            invocation.return_value(new GLib.Variant('(say)', [status, data]));
        if (!this._enabled || token !== this._token) {
            reply('permission_denied');
            return;
        }
        if (blocked.length > 4096 || blocked.some(id => typeof id !== 'string' || !id.length || id.length > 4096) ||
            blocked.reduce((n, id) => n + id.length, 0) > 262144) {
            reply('invalid_argument');
            return;
        }
        if (this._busy) {
            reply('native');
            return;
        }
        let stream;
        let status;
        let operation;
        try {
            status = this._policy(blocked);
            if (status !== 'written') {
                reply(status);
                return;
            }
            const monitor = Main.layoutManager.primaryMonitor;
            const {x, y, width, height} = monitor;
            // Bound even the initial allocation; screenshot_area may render at 2x scale.
            const monitors = cursor ? Main.layoutManager.monitors : [monitor];
            const scale = Math.max(1, ...monitors.map(item => global.display.get_monitor_scale(item.index)));
            if (width <= 0 || height <= 0 || (cursor ? global.stage.width * global.stage.height : width * height) * scale * scale > MAX_PIXELS) {
                reply('no_display');
                return;
            }
            operation = {};
            this._busy = operation;
            const generation = this._generation;
            stream = Gio.MemoryOutputStream.new_resizable();
            const shooter = new Shell.Screenshot();
            if (cursor) {
                // Shell's screenshot module promisifies these APIs at startup.
                // Capture the stage once, then crop the primary monitor before returning bytes.
                const [content, textureScale, cursorContent, point, cursorScale] =
                    await shooter.screenshot_stage_to_content();
                await Shell.Screenshot.composite_to_stream(
                    content.get_texture(),
                    Math.round(x * textureScale), Math.round(y * textureScale),
                    Math.round(width * textureScale), Math.round(height * textureScale),
                    textureScale, cursorContent?.get_texture() ?? null,
                    point.x * textureScale, point.y * textureScale, cursorScale, stream);
            } else {
                await shooter.screenshot_area(x, y, width, height, stream);
            }
            stream.close(null);
            status = this._policy(blocked);
            if (!this._enabled || token !== this._token || generation !== this._generation || status !== 'written') {
                reply(status === 'written' ? 'permission_denied' : status);
                return;
            }
            const bytes = stream.steal_as_bytes();
            if (bytes.get_size() > 32 * 1024 * 1024) {
                reply('native');
                return;
            }
            reply('written', bytes.get_data());
        } catch {
            // Never put window titles, pixels, paths or tokens into errors/logs.
            reply('native');
        } finally {
            if (stream && !stream.is_closed()) stream.close(null);
            if (operation && this._busy === operation)
                this._busy = false;
        }
    }
}
