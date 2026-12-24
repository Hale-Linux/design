import QtQuick
import QtQuick.Shapes

// One number in a thin ring, with its name below.
Item {
    id: gauge

    property string name: ""
    property var percent
    readonly property bool known: percent !== undefined
    readonly property real side: Math.max(24, Math.min(width - 24, height - label.height - 30))

    Shape {
        id: ring
        anchors { horizontalCenter: parent.horizontalCenter; top: parent.top; topMargin: 12 }
        width: gauge.side
        height: gauge.side
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: hale.look.hairline
            strokeWidth: 2
            fillColor: "transparent"
            PathAngleArc { centerX: ring.width / 2; centerY: ring.height / 2; radiusX: ring.width / 2 - 2; radiusY: radiusX; startAngle: 0; sweepAngle: 360 }
        }
        ShapePath {
            strokeColor: (gauge.percent ?? 0) > 90 ? hale.look.red : hale.look.accent
            strokeWidth: 3
            capStyle: ShapePath.RoundCap
            fillColor: "transparent"
            PathAngleArc { centerX: ring.width / 2; centerY: ring.height / 2; radiusX: ring.width / 2 - 2; radiusY: radiusX; startAngle: -90; sweepAngle: 3.6 * Math.max(1, Math.min(100, gauge.percent ?? 0)) }
        }
        Text {
            anchors.centerIn: parent
            text: gauge.known ? Math.round(gauge.percent) : "–"
            color: hale.look.text
            font { family: hale.look.headingFont; pixelSize: Math.round(gauge.side * 0.34) }
        }
    }
    Text {
        id: label
        anchors { bottom: parent.bottom; bottomMargin: 10 }
        width: parent.width
        horizontalAlignment: Text.AlignHCenter
        elide: Text.ElideRight
        text: gauge.name
        color: hale.look.text2
        font { family: hale.look.textFont; pixelSize: hale.size(12) }
    }
}
