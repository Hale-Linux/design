import QtQuick

Row {
    id: state

    readonly property real wide: width / 3

    Gauge { width: state.wide; height: state.height; name: hale.words("İşlemci", "Processor"); percent: hale.data.cpu?.percent }
    Gauge { width: state.wide; height: state.height; name: hale.words("Bellek", "Memory"); percent: hale.data.memory?.percent }
    Gauge { width: state.wide; height: state.height; name: hale.words("Disk", "Disk"); percent: hale.data.disk?.percent }
}
