// KWin puts windows side by side without a gap, but every tile has a padding that a script may set. Nothing runs
// here until a window is put into a tile.
function gap() {
    return Number(readConfig("Gap", 0)) || 0;
}

function pad(window) {
    let tile = window.tile;
    while (tile && tile.parent) {
        tile = tile.parent;
    }
    // Tiles that somebody arranged with Meta+T have a distance of their own, which KDE keeps in its settings.
    if (tile && tile === workspace.tilingForScreen(window.output).rootTile) {
        return;
    }
    if (tile && tile.padding !== gap()) {
        tile.padding = gap();
    }
}

function watch(window) {
    if (window.normalWindow) {
        window.tileChanged.connect(() => pad(window));
        pad(window);
    }
}

workspace.windowList().forEach(watch);
workspace.windowAdded.connect(watch);
options.configChanged.connect(() => workspace.windowList().forEach(pad));
