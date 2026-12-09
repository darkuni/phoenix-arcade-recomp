package board

import "github.com/darkuni/phoenix-arcade-recomp/internal/dipui"

// DIPSpec is Phoenix's switch bank, from MAME's phoenix driver. Switch 8
// (cabinet) isn't on the data bus; this port is always upright.
var DIPSpec = &dipui.Spec{
	Title: "PHOENIX DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "SW1", Port: "DSW0", Default: DefaultDSW0, Switch: [8]int{1, 2, 3, 4, 5, 6, 7}},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x03, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x00, Name: "3"}, {Value: 0x01, Name: "4"}, {Value: 0x02, Name: "5"}, {Value: 0x03, Name: "6"}}},
		{Bank: 0, Mask: 0x0c, Name: "BONUS LIFE", Settings: []dipui.Setting{{Value: 0x00, Name: "3K 30K"}, {Value: 0x04, Name: "4K 40K"}, {Value: 0x08, Name: "5K 50K"}, {Value: 0x0c, Name: "6K 60K"}}},
		{Bank: 0, Mask: 0x10, Name: "COINAGE", Settings: []dipui.Setting{{Value: 0x00, Name: "1 COIN 1 CREDIT"}, {Value: 0x10, Name: "2 COINS 1 CREDIT"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S PHOENIX DRIVER. SAVED WITH YOUR SETTINGS.",
		"F3 OR RIGHT STICK CLICK RESETS ANY TIME.",
	},
}
