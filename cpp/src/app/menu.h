#pragma once

#include "app/handlers.h"
#include "ui/screen.h"

#include <QObject>
#include <QString>

namespace ao::app {

// A list that the player opens to pick something from. A theme opens and closes that of "shouts" with the action
// "shouts.list", and "shouts.open" says whether it is open.
class Menu : public QObject
{
    Q_OBJECT

public:
    Menu(Handlers &handlers, const QString &of, QObject *parent);
    Q_DISABLE_COPY_MOVE(Menu)
    ~Menu() override;

    [[nodiscard]] bool isOpen() const { return m_isOpen; }
    void close() { setOpen(false); }

    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    void setOpen(bool isOpen);

    QString m_of;
    bool m_isOpen = false;
};

} // namespace ao::app
