#pragma once

#include "ao2/packets.h"
#include "json_reader.h"
#include "json_writer.h"
#include "text_reader.h"
#include "text_writer.h"

namespace ao2::detail {

// The packets whose wire form the spec describes in CODECS.md, or whose items mix numbers and text.
void readText(TextReader &in, ARUP &packet);
void writeText(TextWriter &out, const ARUP &packet);
void readJson(JsonReader &in, ARUP &packet);
void writeJson(JsonWriter &out, const ARUP &packet);

void readText(TextReader &in, RTToClient &packet);
void writeText(TextWriter &out, const RTToClient &packet);
void readText(TextReader &in, RTToServer &packet);
void writeText(TextWriter &out, const RTToServer &packet);

} // namespace ao2::detail
