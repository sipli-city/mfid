// Generated code; DO NOT EDIT.

package mfid

var GeneratedSignatures = []MIMEType{
	{
		MIME: "x-content/bagit",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"bagit.txt"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false, TreeMatches: []TreeMatch{{
						Paths:      []string{"data"},
						Typ:        2,
						MatchCase:  false,
						Executable: false,
						NonEmpty:   true}}}},
				Priority: 50,
			},
		},
		Comments: []string{"Bagit bag"},
	},
	{
		MIME: "x-content/image-dcf",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"dcim"},
					Typ:        2,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"Digital photos"},
	},
	{
		MIME: "x-content/video-vcd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"mpegav", "AVSEQ01.DAT"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Video CD"},
	},
	{
		MIME: "x-content/video-svcd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"MPEG2", "AVSEQ01.MPG"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Super Video CD"},
	},
	{
		MIME: "x-content/video-dvd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"VIDEO_TS", "VIDEO_TS.IFO"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"VIDEO_TS", "VIDEO_TS.IFO;1"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"VIDEO_TS.IFO"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"VIDEO_TS.IFO;1"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Video DVD"},
	},
	{
		MIME: "x-content/audio-dvd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"AUDIO_TS", "AUDIO_TS.IFO"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"AUDIO_TS", "AUDIO_TS.IFO;1"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Audio DVD"},
	},
	{
		MIME: "x-content/video-bluray",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"BDAV"},
					Typ:        2,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   true}, {
					Paths:      []string{"BDMV"},
					Typ:        2,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"Blu-ray video disc"},
	},
	{
		MIME: "x-content/video-hddvd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"HVDVD_TS", "HV000I01.IFO"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"HVDVD_TS", "HV001I01.IFO"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"HVDVD_TS", "HVA00001.VTI"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"HD DVD video disc"},
	},
	{
		MIME: "x-content/ebook-reader",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"system", "com.amazon.ebook.booklet.reader"},
					Typ:        0,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{".kobo"},
					Typ:        2,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"E-book reader"},
	},
	{
		MIME: "x-content/image-picturecd",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"PICTURES"},
					Typ:        2,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"Picture CD"},
	},
	{
		MIME: "x-content/ostree-repository",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"var", "lib", "flatpak", "repo"},
					Typ:        2,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   true}, {
					Paths:      []string{"ostree", "repo"},
					Typ:        2,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   true}, {
					Paths:      []string{".ostree"},
					Typ:        2,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"OSTree software updates"},
	},
	{
		MIME: "x-content/unix-software",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{".autorun"},
					Typ:        1,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"autorun"},
					Typ:        1,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"autorun.sh"},
					Typ:        1,
					MatchCase:  true,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"UNIX software"},
	},
	{
		MIME: "x-content/win32-software",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"autorun.exe"},
					Typ:        1,
					MatchCase:  false,
					Executable: true,
					NonEmpty:   false}, {
					Paths:      []string{"autorun.inf"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"Windows software"},
	},
	{
		MIME: "x-content/git",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{".git"},
					Typ:        2,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   true, TreeMatches: []TreeMatch{{
						Paths:      []string{".git", "objects"},
						Typ:        2,
						MatchCase:  false,
						Executable: false,
						NonEmpty:   false, TreeMatches: []TreeMatch{{
							Paths:      []string{".git", "refs"},
							Typ:        2,
							MatchCase:  false,
							Executable: false,
							NonEmpty:   false, TreeMatches: []TreeMatch{{
								Paths:      []string{".git", "HEAD"},
								Typ:        1,
								MatchCase:  false,
								Executable: false,
								NonEmpty:   false}}}}}}}},
				Priority: 50,
			},
		},
		Comments: []string{"Git repository"},
	},
	{
		MIME: "x-content/ocfl-storage",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"0=ocfl_1.0"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}, {
					Paths:      []string{"0=ocfl_1.1"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Oxford Common File Layout (OCFL) storage root"},
	},
	{
		MIME: "x-content/ocfl-object",
		TreeMagic: []TreeMagic{
			{
				TreeMatches: []TreeMatch{{
					Paths:      []string{"0=ocfl_object_1.0"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false, TreeMatches: []TreeMatch{{
						Paths:      []string{"inventory.json"},
						Typ:        1,
						MatchCase:  false,
						Executable: false,
						NonEmpty:   false, TreeMatches: []TreeMatch{{
							Paths:      []string{"v1"},
							Typ:        2,
							MatchCase:  false,
							Executable: false,
							NonEmpty:   false}}}}}, {
					Paths:      []string{"0=ocfl_object_1.1"},
					Typ:        1,
					MatchCase:  false,
					Executable: false,
					NonEmpty:   false, TreeMatches: []TreeMatch{{
						Paths:      []string{"inventory.json"},
						Typ:        1,
						MatchCase:  false,
						Executable: false,
						NonEmpty:   false, TreeMatches: []TreeMatch{{
							Paths:      []string{"v1"},
							Typ:        2,
							MatchCase:  false,
							Executable: false,
							NonEmpty:   false}}}}}},
				Priority: 50,
			},
		},
		Comments: []string{"Oxford Common File Layout (OCFL) object"},
	},
}
