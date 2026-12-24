import QtQuick

Item {
    id: month

    // They change at midnight only, not with every minute.
    readonly property int year: hale.now.getFullYear()
    readonly property int number: hale.now.getMonth()
    readonly property int today: hale.now.getDate()
    readonly property int first: Qt.locale().firstDayOfWeek
    readonly property int before: (new Date(year, number, 1).getDay() - first + 7) % 7
    readonly property int days: new Date(year, number + 1, 0).getDate()
    readonly property real cell: (width - 32) / 7
    readonly property real line: (height - title.height - 44) / 7

    Text {
        id: title
        anchors { left: parent.left; right: parent.right; top: parent.top; margins: 20 }
        text: Qt.locale().standaloneMonthName(month.number) + " " + month.year
        elide: Text.ElideRight
        color: hale.look.text
        font { family: hale.look.headingFont; pixelSize: hale.size(18) }
    }
    Grid {
        x: 16
        anchors { top: title.bottom; topMargin: 10 }
        columns: 7

        Repeater {
            model: 7
            delegate: Text {
                required property int index
                width: month.cell
                height: month.line
                horizontalAlignment: Text.AlignHCenter
                verticalAlignment: Text.AlignVCenter
                text: Qt.locale().dayName((month.first + index) % 7, Locale.NarrowFormat)
                color: hale.look.text3
                font { family: hale.look.textFont; pixelSize: Math.min(hale.size(12), month.line * 0.6) }
            }
        }
        Repeater {
            model: month.before + month.days
            delegate: Item {
                id: day
                required property int index
                readonly property int date: index - month.before + 1
                readonly property bool now: date === month.today
                width: month.cell
                height: month.line

                Rectangle {
                    anchors.centerIn: parent
                    width: Math.min(day.width, day.height) - 1
                    height: width
                    radius: width / 2
                    visible: day.now
                    color: "transparent"
                    border { width: 2; color: hale.look.ring }
                }
                Text {
                    anchors.centerIn: parent
                    visible: day.date > 0
                    text: day.date
                    color: hale.look.text
                    font { family: hale.look.textFont; weight: day.now ? Font.DemiBold : Font.Normal; pixelSize: Math.min(hale.size(13), month.line * 0.62) }
                }
            }
        }
    }
}
