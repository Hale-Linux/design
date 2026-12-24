import QtQuick

// The list is kept by the widget. New entries come through the assistant, a press marks one as done.
Item {
    id: list

    readonly property var items: hale.kept.items ?? [
        { text: hale.words("Buraya bas, bitmiş sayılsın", "Press here to mark it as done"), done: false },
        { text: hale.words("Aşağıdan yenisini ekle", "Add a new one below"), done: false }
    ]
    readonly property bool finished: items.some(item => item.done)

    function toggle(index) {
        hale.keep("items", items.map((item, at) => at === index ? { text: item.text, done: !item.done } : item));
    }

    Text {
        id: title
        anchors { left: parent.left; right: parent.right; top: parent.top; margins: 20 }
        text: hale.words("Yapılacaklar", "To do")
        elide: Text.ElideRight
        color: hale.look.text
        font { family: hale.look.headingFont; pixelSize: hale.size(18) }
    }
    ListView {
        id: rows
        anchors { left: parent.left; right: parent.right; top: title.bottom; bottom: links.top; leftMargin: 20; rightMargin: 20; topMargin: 12; bottomMargin: 10 }
        clip: true
        spacing: 2
        model: list.items
        delegate: Item {
            id: entry
            required property var modelData
            required property int index
            width: rows.width
            height: words.implicitHeight + 12

            Rectangle {
                y: 6 + (hale.size(14) * 1.25 - height) / 2
                width: 14; height: 14; radius: 7
                color: entry.modelData.done ? hale.look.ring : "transparent"
                border { width: 2; color: hale.look.ring }
            }
            Text {
                id: words
                anchors { left: parent.left; leftMargin: 26; right: parent.right; verticalCenter: parent.verticalCenter }
                text: entry.modelData.text
                textFormat: Text.PlainText
                wrapMode: Text.Wrap
                maximumLineCount: 2
                elide: Text.ElideRight
                color: entry.modelData.done ? hale.look.text3 : hale.look.text
                font { family: hale.look.textFont; pixelSize: hale.size(14); strikeout: entry.modelData.done }
            }
            TapHandler { onTapped: list.toggle(entry.index) }
        }
    }
    Row {
        id: links
        anchors { left: parent.left; bottom: parent.bottom; margins: 20 }
        spacing: 20

        Text {
            text: hale.words("Yeni ekle", "Add one")
            color: hale.look.accent
            font { family: hale.look.textFont; pixelSize: hale.size(13) }
            TapHandler { onTapped: hale.ask(hale.words("Yapılacaklar parçasına şunu ekle: ", "Add this to the to do widget: ")) }
        }
        Text {
            visible: list.finished
            text: hale.words("Bitenleri kaldır", "Remove what is done")
            color: hale.look.accent
            font { family: hale.look.textFont; pixelSize: hale.size(13) }
            TapHandler { onTapped: hale.keep("items", list.items.filter(item => !item.done)) }
        }
    }
}
