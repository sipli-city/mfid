// Generated code; DO NOT EDIT.

package mfid

var GeneratedSignatures = []MIMEType{
	{
		MIME: "x-content/bagit",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"bagit.txt"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false, TreeMatches: []TreeMatch{{
						Paths:     []string{"data"},
						Typ:       2,
						MatchCase: false,
						Exe:       0,
						NonEmpty:  true}}}},
				Priority: 50,
			},
		},
		Comments: []string{"Bagit bag"},
		MaxLen:   1,
	},
	{
		MIME: "x-content/image-dcf",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"dcim"},
					Typ:       2,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  true}},
				Priority: 50,
			},
		},
		Comments: []string{"Digital photos"},
		MaxLen:   1,
	},
	{
		MIME: "x-content/video-vcd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"mpegav", "AVSEQ01.DAT"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"Video CD"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/video-svcd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"MPEG2", "AVSEQ01.MPG"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"Super Video CD"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/video-dvd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"VIDEO_TS", "VIDEO_TS.IFO"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"VIDEO_TS", "VIDEO_TS.IFO;1"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"VIDEO_TS.IFO"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"VIDEO_TS.IFO;1"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"Video DVD"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/audio-dvd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"AUDIO_TS", "AUDIO_TS.IFO"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"AUDIO_TS", "AUDIO_TS.IFO;1"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"Audio DVD"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/video-bluray",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"BDAV"},
					Typ:       2,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  true}, {
					Paths:     []string{"BDMV"},
					Typ:       2,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  true}},
				Priority: 50,
			},
		},
		Comments: []string{"Blu-ray video disc"},
		MaxLen:   1,
	},
	{
		MIME: "x-content/video-hddvd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"HVDVD_TS", "HV000I01.IFO"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"HVDVD_TS", "HV001I01.IFO"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"HVDVD_TS", "HVA00001.VTI"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"HD DVD video disc"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/ebook-reader",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{".kobo"},
					Typ:       2,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  true}, {
					Paths:     []string{"system", "com.amazon.ebook.booklet.reader"},
					Typ:       0,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"E-book reader"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/image-picturecd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"PICTURES"},
					Typ:       2,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  true}},
				Priority: 50,
			},
		},
		Comments: []string{"Picture CD"},
		MaxLen:   1,
	},
	{
		MIME: "x-content/ostree-repository",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{".ostree"},
					Typ:       2,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  true}, {
					Paths:     []string{"ostree", "repo"},
					Typ:       2,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  true}, {
					Paths:     []string{"var", "lib", "flatpak", "repo"},
					Typ:       2,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  true}},
				Priority: 50,
			},
		},
		Comments: []string{"OSTree software updates"},
		MaxLen:   4,
	},
	{
		MIME: "x-content/unix-software",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{".autorun"},
					Typ:       1,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"autorun"},
					Typ:       1,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"autorun.sh"},
					Typ:       1,
					MatchCase: true,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"UNIX software"},
		MaxLen:          1,
	},
	{
		MIME: "x-content/win32-software",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"autorun.exe"},
					Typ:       1,
					MatchCase: false,
					Exe:       1,
					NonEmpty:  false}, {
					Paths:     []string{"autorun.inf"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"Windows software"},
		MaxLen:          1,
	},
	{
		MIME: "x-content/git",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{".git"},
					Typ:       2,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  true, TreeMatches: []TreeMatch{{
						Paths:     []string{".git", "objects"},
						Typ:       2,
						MatchCase: false,
						Exe:       0,
						NonEmpty:  false, TreeMatches: []TreeMatch{{
							Paths:     []string{".git", "refs"},
							Typ:       2,
							MatchCase: false,
							Exe:       0,
							NonEmpty:  false, TreeMatches: []TreeMatch{{
								Paths:     []string{".git", "HEAD"},
								Typ:       1,
								MatchCase: false,
								Exe:       0,
								NonEmpty:  false}}}}}}}},
				Priority: 50,
			},
		},
		Comments: []string{"Git repository"},
		MaxLen:   2,
	},
	{
		MIME: "x-content/ocfl-storage",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"0=ocfl_1.0"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}, {
					Paths:     []string{"0=ocfl_1.1"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false}},
				Priority: 50,
			},
		},
		Comments: []string{"Oxford Common File Layout (OCFL) storage root"},
		MaxLen:   1,
	},
	{
		MIME: "x-content/ocfl-object",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:     []string{"0=ocfl_object_1.0"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false, TreeMatches: []TreeMatch{{
						Paths:     []string{"inventory.json"},
						Typ:       1,
						MatchCase: false,
						Exe:       0,
						NonEmpty:  false, TreeMatches: []TreeMatch{{
							Paths:     []string{"v1"},
							Typ:       2,
							MatchCase: false,
							Exe:       0,
							NonEmpty:  false}}}}}, {
					Paths:     []string{"0=ocfl_object_1.1"},
					Typ:       1,
					MatchCase: false,
					Exe:       0,
					NonEmpty:  false, TreeMatches: []TreeMatch{{
						Paths:     []string{"inventory.json"},
						Typ:       1,
						MatchCase: false,
						Exe:       0,
						NonEmpty:  false, TreeMatches: []TreeMatch{{
							Paths:     []string{"v1"},
							Typ:       2,
							MatchCase: false,
							Exe:       0,
							NonEmpty:  false}}}}}},
				Priority: 50,
			},
		},
		Comments: []string{"Oxford Common File Layout (OCFL) object"},
		MaxLen:   1,
	},
}
