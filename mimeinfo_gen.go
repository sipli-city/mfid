// Generated code; DO NOT EDIT.

package mfid

import "github.com/sipli-city/mfid/internal/mapping"

var GeneratedSignatures = []mapping.MIMEType{
	{
		MIME:   "x-content/image-dcf",
		MaxLen: 1,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"dcim"}, Type: "directory", MatchCase: false,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"Digital photos"},
	},
	{
		MIME:   "x-content/video-vcd",
		MaxLen: 2,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"mpegav", "AVSEQ01.DAT"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Video CD"},
	},
	{
		MIME:   "x-content/video-svcd",
		MaxLen: 2,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"MPEG2", "AVSEQ01.MPG"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Super Video CD"},
	},
	{
		MIME:   "x-content/video-dvd",
		MaxLen: 2,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"VIDEO_TS", "VIDEO_TS.IFO"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"VIDEO_TS", "VIDEO_TS.IFO;1"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"VIDEO_TS.IFO"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"VIDEO_TS.IFO;1"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Video DVD"},
	},
	{
		MIME:   "x-content/audio-dvd",
		MaxLen: 2,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"AUDIO_TS", "AUDIO_TS.IFO"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"AUDIO_TS", "AUDIO_TS.IFO;1"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"Audio DVD"},
	},
	{
		MIME:   "x-content/video-bluray",
		MaxLen: 1,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"BDAV"}, Type: "directory", MatchCase: false,
					Executable: false,
					NonEmpty:   true}, {
					Paths: []string{"BDMV"}, Type: "directory", MatchCase: false,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"Blu-ray video disc"},
	},
	{
		MIME:   "x-content/video-hddvd",
		MaxLen: 2,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"HVDVD_TS", "HV000I01.IFO"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"HVDVD_TS", "HV001I01.IFO"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"HVDVD_TS", "HVA00001.VTI"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"HD DVD video disc"},
	},
	{
		MIME:   "x-content/ebook-reader",
		MaxLen: 2,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{".kobo"}, Type: "directory", MatchCase: false,
					Executable: false,
					NonEmpty:   true}, {
					Paths: []string{"system", "com.amazon.ebook.booklet.reader"}, MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		Comments: []string{"E-book reader"},
	},
	{
		MIME:   "x-content/image-picturecd",
		MaxLen: 1,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"PICTURES"}, Type: "directory", MatchCase: true,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"Picture CD"},
	},
	{
		MIME:   "x-content/ostree-repository",
		MaxLen: 4,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{".ostree"}, Type: "directory", MatchCase: true,
					Executable: false,
					NonEmpty:   true}, {
					Paths: []string{"ostree", "repo"}, Type: "directory", MatchCase: true,
					Executable: false,
					NonEmpty:   true}, {
					Paths: []string{"var", "lib", "flatpak", "repo"}, Type: "directory", MatchCase: true,
					Executable: false,
					NonEmpty:   true}},
				Priority: 50,
			},
		},
		Comments: []string{"OSTree software updates"},
	},
	{
		MIME:   "x-content/unix-software",
		MaxLen: 1,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{".autorun"}, Type: "file", MatchCase: true,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"autorun"}, Type: "file", MatchCase: true,
					Executable: false,
					NonEmpty:   false}, {
					Paths: []string{"autorun.sh"}, Type: "file", MatchCase: true,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"UNIX software"},
	},
	{
		MIME:   "x-content/win32-software",
		MaxLen: 1,
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Paths: []string{"autorun.exe"}, Type: "file", MatchCase: false,
					Executable: true,
					NonEmpty:   false}, {
					Paths: []string{"autorun.inf"}, Type: "file", MatchCase: false,
					Executable: false,
					NonEmpty:   false}},
				Priority: 50,
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"Windows software"},
	},
}
