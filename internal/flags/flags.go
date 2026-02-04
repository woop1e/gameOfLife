package flags

import "flag"

var (
	Verbose     bool
	DelayMs     int
	Help        bool
	Colored     bool
	Random      string
	File        string
	EdgesPortal bool
	Fullscreen  bool
	Footprints  bool
)

func SetupFlags() {
	flag.BoolVar(&Verbose, "verbose", false, "displays information about the map size, the number of ticks, speed, map name, etc")
	flag.IntVar(&DelayMs, "delay-ms", 2500, "animation speed in milliseconds")
	flag.BoolVar(&Help, "help", false, "provides information about the program's capabilities and shows all implemented flags")
	flag.BoolVar(&Colored, "colored", false, "set colors to cells")
	flag.StringVar(&Random, "random", "", "generate random grid of WxH")
	flag.StringVar(&File, "file", "", "load the initial grid from a specified file")
	flag.BoolVar(&EdgesPortal, "edges-portal", false, "enable portal edges where cells wrap around")
	flag.BoolVar(&Fullscreen, "fullscreen", false, "adjust the grid to fit the terminal size")
	flag.BoolVar(&Footprints, "footprints", false, "add traces of visited cells")
}