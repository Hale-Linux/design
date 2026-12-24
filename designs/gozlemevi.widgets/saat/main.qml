import QtQuick
import QtQuick.Shapes

// The time, in a ring that fills from midnight to midnight.
Item {
    id: clock

    readonly property real side: Math.min(width, height)
    readonly property real part: (hale.now.getHours() * 60 + hale.now.getMinutes()) / 1440

    Shape {
        id: ring
        anchors.centerIn: parent
        width: clock.side
        height: clock.side
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: hale.look.hairline
            strokeWidth: 2
            fillColor: "transparent"
            PathAngleArc { centerX: ring.width / 2; centerY: ring.height / 2; radiusX: ring.width / 2 - 8; radiusY: radiusX; startAngle: 0; sweepAngle: 360 }
        }
        ShapePath {
            strokeColor: hale.look.ring
            strokeWidth: 4
            capStyle: ShapePath.RoundCap
            fillColor: "transparent"
            PathAngleArc { centerX: ring.width / 2; centerY: ring.height / 2; radiusX: ring.width / 2 - 8; radiusY: radiusX; startAngle: -90; sweepAngle: Math.max(1, 360 * clock.part) }
        }
    }
    Column {
        anchors.centerIn: parent
        width: clock.side * 0.72
        spacing: Math.round(clock.side * 0.02)

        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: hale.clock(hale.now)
            fontSizeMode: Text.HorizontalFit
            minimumPixelSize: 12
            color: hale.look.text
            font { family: hale.look.headingFont; pixelSize: Math.round(clock.side * 0.25) }
        }
        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: hale.now.toLocaleDateString(Qt.locale(), "d MMMM")
            elide: Text.ElideRight
            color: hale.look.text
            font { family: hale.look.textFont; pixelSize: hale.size(16) }
        }
        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            text: hale.now.toLocaleDateString(Qt.locale(), "dddd")
            elide: Text.ElideRight
            color: hale.look.text2
            font { family: hale.look.textFont; pixelSize: hale.size(14) }
        }
    }
}
