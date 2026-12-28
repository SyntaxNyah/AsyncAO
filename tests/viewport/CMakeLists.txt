# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

asyncao_add_test(scene LIBRARIES ao_viewport)
asyncao_add_test(viewport LIBRARIES ao_viewport Qt6::GuiPrivate)
asyncao_add_test(movement LIBRARIES ao_viewport)
asyncao_add_test(shownlook LIBRARIES ao_viewport)
