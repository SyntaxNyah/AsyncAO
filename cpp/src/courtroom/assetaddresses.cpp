#include "courtroom/assetaddresses.h"

#include <QStringList>

namespace ao::courtroom {

using namespace Qt::StringLiterals;

namespace {

QString shoutName(ao2::ShoutModifier shout, const QString &customName)
{
    switch (shout) {
    case ao2::ShoutModifier::hold_it:
        return u"holdit"_s;
    case ao2::ShoutModifier::objection:
        return u"objection"_s;
    case ao2::ShoutModifier::take_that:
        return u"takethat"_s;
    case ao2::ShoutModifier::custom: {
        // Other clients send the name of a file.
        const qsizetype format = customName.lastIndexOf(u'.');
        const QString name = format > 0 ? customName.first(format) : customName;
        return name.isEmpty() ? u"custom"_s : u"custom_objections/"_s + name;
    }
    case ao2::ShoutModifier::none:
        break;
    }
    return {};
}

} // namespace

AssetAddresses::AssetAddresses(const QString &address)
{
    QUrl url(address.trimmed());
    if ((url.scheme() != u"http" && url.scheme() != u"https") || url.host().isEmpty()) {
        return;
    }
    url.setQuery(QString());
    url.setFragment(QString());
    QString path = url.path(QUrl::FullyDecoded);
    while (path.endsWith(u'/')) {
        path.chop(1);
    }
    url.setPath(path + u'/', QUrl::DecodedMode);
    m_base = url;
}

QUrl AssetAddresses::file(const QString &path) const
{
    if (m_base.isEmpty()) {
        return {};
    }
    QStringList parts;
    QString slashes = path;
    slashes.replace(u'\\', u'/');
    const QStringList given = slashes.split(u'/', Qt::SkipEmptyParts);
    for (const QString &part : given) {
        if (part == u"..") {
            if (!parts.isEmpty()) {
                parts.removeLast();
            }
        } else if (part != u".") {
            parts.append(part.toLower());
        }
    }
    QUrl url = m_base;
    url.setPath(m_base.path(QUrl::FullyDecoded) + parts.join(u'/'), QUrl::DecodedMode);
    return url;
}

QUrl AssetAddresses::characterIcon(const QString &character) const
{
    return file(u"characters/%1/char_icon"_s.arg(character));
}

QUrl AssetAddresses::emoteButton(const QString &character, qsizetype number, bool isChosen) const
{
    return file(u"characters/%1/emotions/button%2_%3"_s.arg(character).arg(number).arg(isChosen ? u"on"_s : u"off"_s));
}

QUrl AssetAddresses::characterFile(const QString &character) const
{
    return file(u"characters/%1/char.ini"_s.arg(character));
}

QUrl AssetAddresses::preanimation(const QString &character, const QString &name) const
{
    return file(u"characters/%1/%2"_s.arg(character, name));
}

QUrl AssetAddresses::backgroundFile(const QString &background) const
{
    return backgroundPicture(background, u"design.ini"_s);
}

QUrl AssetAddresses::backgroundPicture(const QString &background, const QString &picture) const
{
    return file(u"background/%1/%2"_s.arg(background, picture));
}

QUrl AssetAddresses::sound(const QString &name) const
{
    return file(u"sounds/general/"_s + name);
}

QUrl AssetAddresses::evidence(const QString &picture) const
{
    return picture.isEmpty() ? QUrl() : file(u"evidence/"_s + picture);
}

QUrl AssetAddresses::music(const QString &name) const
{
    return file(u"sounds/music/"_s + name);
}

QList<QUrl> AssetAddresses::emote(const QString &character, const QString &emote, EmotePicture picture) const
{
    const QString folder = u"characters/%1/"_s.arg(character);
    const auto withPrefix = [this, &folder, &emote](const QString &prefix) {
        return QList{file(folder + prefix + emote), file(folder + prefix + u'/' + emote)};
    };
    // The bare name of an emote shows no more than its idle picture, so nothing is played after the text for it.
    switch (picture) {
    case EmotePicture::Idle:
        return withPrefix(u"(a)"_s) << file(folder + emote);
    case EmotePicture::Talking:
        return withPrefix(u"(b)"_s) << file(folder + emote);
    case EmotePicture::AfterText:
        break;
    }
    return withPrefix(u"(c)"_s);
}

QList<QUrl> AssetAddresses::ownOrShared(const QString &character, const QString &chatbox, const QString &name) const
{
    QList<QUrl> urls{file(u"characters/%1/%2"_s.arg(character, name))};
    if (!chatbox.isEmpty() && chatbox.compare(u"default", Qt::CaseInsensitive) != 0) {
        urls << file(u"misc/%1/%2"_s.arg(chatbox, name));
    }
    return urls << file(u"misc/default/"_s + name);
}

QList<QUrl> AssetAddresses::shoutPicture(const QString &character, const QString &chatbox, ao2::ShoutModifier shout,
                                         const QString &customName) const
{
    const QString name = shoutName(shout, customName);
    return ownOrShared(character, chatbox, shout == ao2::ShoutModifier::custom ? name : name + u"_bubble"_s);
}

QList<QUrl> AssetAddresses::shoutSound(const QString &character, const QString &chatbox, ao2::ShoutModifier shout,
                                       const QString &customName) const
{
    return ownOrShared(character, chatbox, shoutName(shout, customName));
}

QList<QUrl> AssetAddresses::speedLines(const QString &character, const QString &chatbox, const QString &position) const
{
    const bool isProsecution = position.startsWith(u"pro") || position == u"hlp" || position.startsWith(u"wit");
    return ownOrShared(character, chatbox, isProsecution ? u"prosecution_speedlines"_s : u"defense_speedlines"_s);
}

// AO2-Client's StickerAnimationLayer: the chatbox before the theme.
QList<QUrl> AssetAddresses::sticker(const QString &character, const QString &chatbox) const
{
    const QString name = u"sticker/"_s + character;
    QList<QUrl> urls;
    if (!chatbox.isEmpty()) {
        urls << shared(chatbox, name);
    }
    return urls << file(u"themes/default/"_s + name);
}

// Servers have the theme where webAO looks for it.
QList<QUrl> AssetAddresses::effect(const QString &folder, const QString &name) const
{
    QList<QUrl> urls{file(u"themes/default/effects/"_s + name)};
    if (!folder.isEmpty()) {
        urls << shared(folder, name);
    }
    return urls;
}

// AO2-Client's initialize_chatbox (courtroom.cpp).
QList<QUrl> AssetAddresses::chatbox(const QString &folder, ChatboxPicture picture) const
{
    switch (picture) {
    case ChatboxPicture::Usual:
        break;
    case ChatboxPicture::Nameless:
        return {shared(folder, u"chatblank"_s), shared(folder, u"chat"_s), shared(folder, u"chatbox"_s)};
    case ChatboxPicture::Wide:
        return {shared(folder, u"chatmed"_s), shared(folder, u"chatboxmed"_s)};
    case ChatboxPicture::Widest:
        return {shared(folder, u"chatbig"_s), shared(folder, u"chatboxbig"_s)};
    }
    return {shared(folder, u"chat"_s), shared(folder, u"chatbox"_s)};
}

QList<QUrl> AssetAddresses::blips(const QString &name) const
{
    return {file(u"sounds/blips/"_s + name), file(u"sounds/general/sfx-blip"_s + name), sound(name)};
}

} // namespace ao::courtroom
