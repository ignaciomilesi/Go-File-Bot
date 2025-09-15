package guiConfig

import (
	g "github.com/AllenDang/giu"
)

func Esquema() {

	g.Window("Config").Size(900, 200).Pos(10, 10).
		Flags(g.WindowFlagsNoCollapse|g.WindowFlagsNoDocking|g.WindowFlagsNoResize).Layout(

		g.PrepareMsgbox(),
		NuevoShowConfig(),
	)

}
