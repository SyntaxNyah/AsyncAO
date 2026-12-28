// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/desktopnotifier.h"

#include <QLoggingCategory>
#include <QSettings>

#include <utility>

#ifdef Q_OS_WIN
#ifdef __MINGW32__
// In these headers boolean and BYTE are the same type, so the second of two templates for them would not compile.
#define ____FIReference_1_boolean_INTERFACE_DEFINED__ // NOLINT(bugprone-reserved-identifier)
#endif
#include <roapi.h>
#include <windows.data.xml.dom.h>
#include <windows.ui.notifications.h>
#include <wrl/client.h>
#include <wrl/wrappers/corewrappers.h>
#endif

namespace ao::app {

using namespace Qt::StringLiterals;

#ifdef Q_OS_WIN

namespace {

Q_STATIC_LOGGING_CATEGORY(lcNotifier, "ao.app.notifier", QtInfoMsg)

namespace dom = ABI::Windows::Data::Xml::Dom;
namespace toast = ABI::Windows::UI::Notifications;
using Microsoft::WRL::ComPtr;
using Microsoft::WRL::Wrappers::HString;

HString textFor(const QString &text)
{
    HString made;
    made.Set(qUtf16Printable(text), static_cast<unsigned int>(text.size()));
    return made;
}

// What XML cannot have would make Windows refuse all of it.
QString escaped(QString text)
{
    text.removeIf([](QChar letter) { return letter < u' ' || letter.isNonCharacter(); });
    // Half a pair of letters becomes a sign that is allowed.
    return QString::fromUtf8(text.toUtf8()).toHtmlEscaped();
}

// Windows shows nothing for a program that it does not know.
void introduce(const QString &id, const QString &name)
{
    QSettings known(uR"(HKEY_CURRENT_USER\Software\Classes\AppUserModelId\)"_s + id, QSettings::NativeFormat);
    if (known.value("DisplayName").toString() != name) {
        known.setValue("DisplayName", name);
    }
}

HRESULT showToast(const QString &id, const QString &xml)
{
    ComPtr<IInspectable> document;
    HRESULT result = RoActivateInstance(textFor(u"Windows.Data.Xml.Dom.XmlDocument"_s).Get(), &document);
    ComPtr<dom::IXmlDocumentIO> text;
    if (SUCCEEDED(result)) {
        result = document.As(&text);
    }
    if (SUCCEEDED(result)) {
        result = text->LoadXml(textFor(xml).Get());
    }
    ComPtr<dom::IXmlDocument> content;
    if (SUCCEEDED(result)) {
        result = document.As(&content);
    }
    ComPtr<toast::IToastNotificationFactory> factory;
    if (SUCCEEDED(result)) {
        result = RoGetActivationFactory(textFor(u"Windows.UI.Notifications.ToastNotification"_s).Get(),
                                        IID_PPV_ARGS(&factory));
    }
    ComPtr<toast::IToastNotification> made;
    if (SUCCEEDED(result)) {
        result = factory->CreateToastNotification(content.Get(), &made);
    }
    ComPtr<toast::IToastNotificationManagerStatics> manager;
    if (SUCCEEDED(result)) {
        result = RoGetActivationFactory(textFor(u"Windows.UI.Notifications.ToastNotificationManager"_s).Get(),
                                        IID_PPV_ARGS(&manager));
    }
    ComPtr<toast::IToastNotifier> notifier;
    if (SUCCEEDED(result)) {
        result = manager->CreateToastNotifierWithId(textFor(id).Get(), &notifier);
    }
    return SUCCEEDED(result) ? notifier->Show(made.Get()) : result;
}

} // namespace

void DesktopNotifier::show(const QString &title, const QString &text)
{
    m_thread.start([id = m_id, name = m_name, title, text] {
        introduce(id, name);
        // The program plays a sound of its own.
        const QString xml = u"<toast><visual><binding template=\"ToastGeneric\"><text>%1</text><text>%2</text>"
                            "</binding></visual><audio silent=\"true\"/></toast>"_s.arg(escaped(title), escaped(text));
        const HRESULT started = RoInitialize(RO_INIT_MULTITHREADED);
        const HRESULT result = showToast(id, xml);
        if (FAILED(result)) {
            qCWarning(lcNotifier).noquote() << "Windows did not show a notification:" << qt_error_string(result);
        }
        if (SUCCEEDED(started)) {
            RoUninitialize();
        }
    });
}

#else

void DesktopNotifier::show(const QString & /*title*/, const QString & /*text*/) { }

#endif

DesktopNotifier::DesktopNotifier(QString id, QString name) : m_id(std::move(id)), m_name(std::move(name))
{
    m_thread.setMaxThreadCount(1);
}

DesktopNotifier::~DesktopNotifier() = default;

} // namespace ao::app
