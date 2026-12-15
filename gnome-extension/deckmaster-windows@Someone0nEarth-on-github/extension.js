// Tells deckmaster about the windows of a GNOME session. On Wayland there is
// no other way to learn which window is active.
//
// While enabled the extension owns a bus name of its own, so deckmaster can
// watch it come and go:
//   bus name   com.github.deckmaster.Windows
//   path       /com/github/deckmaster/Windows
//   interface  com.github.deckmaster.Windows

import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import GdkPixbuf from 'gi://GdkPixbuf';
import Shell from 'gi://Shell';
import St from 'gi://St';

import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';

const BUS_NAME = 'com.github.deckmaster.Windows';
const PATH = '/com/github/deckmaster/Windows';
const INTERFACE = `
<node>
  <interface name="com.github.deckmaster.Windows">
    <method name="ActiveWindow">
      <arg type="t" direction="out" name="id"/>
      <arg type="s" direction="out" name="class"/>
      <arg type="s" direction="out" name="title"/>
    </method>
    <method name="Icon">
      <arg type="t" direction="in" name="id"/>
      <arg type="u" direction="in" name="size"/>
      <arg type="ay" direction="out" name="png"/>
    </method>
    <method name="Activate">
      <arg type="t" direction="in" name="id"/>
    </method>
    <method name="Close">
      <arg type="t" direction="in" name="id"/>
    </method>
    <signal name="ActiveWindowChanged">
      <arg type="t" name="id"/>
      <arg type="s" name="class"/>
      <arg type="s" name="title"/>
    </signal>
    <signal name="WindowClosed">
      <arg type="t" name="id"/>
    </signal>
  </interface>
</node>`;

export default class DeckmasterWindows extends Extension {
    enable() {
        this._dbus = Gio.DBusExportedObject.wrapJSObject(INTERFACE, this);
        this._dbus.export(Gio.DBus.session, PATH);
        // the object has to be there before the name announces it
        this._nameId = Gio.bus_own_name_on_connection(
            Gio.DBus.session, BUS_NAME, Gio.BusNameOwnerFlags.NONE, null, null);

        this._focusId = global.display.connect('notify::focus-window', () => {
            const win = global.display.focus_window;
            // no window has the focus in the overview: keep the last one
            if (win)
                this._emit('ActiveWindowChanged', '(tss)', this._describe(win));
        });
        this._destroyId = global.window_manager.connect('destroy', (_wm, actor) => {
            const win = actor.meta_window;
            if (win)
                this._emit('WindowClosed', '(t)', [win.get_id()]);
        });
    }

    disable() {
        global.display.disconnect(this._focusId);
        global.window_manager.disconnect(this._destroyId);
        this._focusId = null;
        this._destroyId = null;

        Gio.bus_unown_name(this._nameId);
        this._nameId = null;
        this._dbus.unexport();
        this._dbus = null;
    }

    _emit(signal, signature, values) {
        this._dbus.emit_signal(signal, new GLib.Variant(signature, values));
    }

    _describe(win) {
        const app = Shell.WindowTracker.get_default().get_window_app(win);
        const cls = win.get_wm_class() ?? app?.get_id() ?? '';
        return [win.get_id(), cls, win.get_title() ?? ''];
    }

    _find(id) {
        return global.get_window_actors()
            .map(actor => actor.meta_window)
            .find(win => win.get_id() === id);
    }

    ActiveWindow() {
        const win = global.display.focus_window;
        return win ? this._describe(win) : [0, '', ''];
    }

    // Returns the icon of the window's application as a PNG image, empty if
    // there is none.
    Icon(id, size) {
        let png = [];
        try {
            const win = this._find(id);
            const app = win && Shell.WindowTracker.get_default().get_window_app(win);
            const icon = app?.get_icon();
            const info = icon && new St.IconTheme().lookup_by_gicon(
                icon, size, St.IconLookupFlags.FORCE_SIZE);
            const file = info?.get_filename();
            if (file) {
                const pixbuf = GdkPixbuf.Pixbuf.new_from_file_at_size(file, size, size);
                const [ok, buffer] = pixbuf.save_to_bufferv('png', [], []);
                if (ok)
                    png = buffer;
            }
        } catch (e) {
            console.warn(`deckmaster: no icon for window ${id}: ${e}`);
        }
        return new GLib.Variant('(ay)', [png]);
    }

    Activate(id) {
        this._find(id)?.activate(global.get_current_time());
    }

    Close(id) {
        this._find(id)?.delete(global.get_current_time());
    }
}
