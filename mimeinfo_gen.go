// Generated code; DO NOT EDIT.

package mfid

import "github.com/sipli-city/mfid/internal/mapping"

var TreeSignatures = []mapping.MIMEType{
	{
		MIME: "x-content/image-dcf",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "dcim",
				}},
			},
		},
		Comments: []string{"Digital photos"},
	},
	{
		MIME: "x-content/video-vcd",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "mpegav/AVSEQ01.DAT",
				}},
			},
		},
		Comments: []string{"Video CD"},
	},
	{
		MIME: "x-content/video-svcd",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "MPEG2/AVSEQ01.MPG",
				}},
			},
		},
		Comments: []string{"Super Video CD"},
	},
	{
		MIME: "x-content/video-dvd",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "VIDEO_TS/VIDEO_TS.IFO",
				}, {
					Path: "VIDEO_TS/VIDEO_TS.IFO;1",
				}, {
					Path: "VIDEO_TS.IFO",
				}, {
					Path: "VIDEO_TS.IFO;1",
				}},
			},
		},
		Comments: []string{"Video DVD"},
	},
	{
		MIME: "x-content/audio-dvd",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "AUDIO_TS/AUDIO_TS.IFO",
				}, {
					Path: "AUDIO_TS/AUDIO_TS.IFO;1",
				}},
			},
		},
		Comments: []string{"Audio DVD"},
	},
	{
		MIME: "x-content/video-bluray",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "BDAV",
				}, {
					Path: "BDMV",
				}},
			},
		},
		Comments: []string{"Blu-ray video disc"},
	},
	{
		MIME: "x-content/video-hddvd",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "HVDVD_TS/HV000I01.IFO",
				}, {
					Path: "HVDVD_TS/HV001I01.IFO",
				}, {
					Path: "HVDVD_TS/HVA00001.VTI",
				}},
			},
		},
		Comments: []string{"HD DVD video disc"},
	},
	{
		MIME: "x-content/ebook-reader",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: ".kobo",
				}, {
					Path: "system/com.amazon.ebook.booklet.reader",
				}},
			},
		},
		Comments: []string{"E-book reader"},
	},
	{
		MIME: "x-content/image-picturecd",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "PICTURES",
				}},
			},
		},
		Comments: []string{"Picture CD"},
	},
	{
		MIME: "x-content/ostree-repository",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: ".ostree",
				}, {
					Path: "ostree/repo",
				}, {
					Path: "var/lib/flatpak/repo",
				}},
			},
		},
		Comments: []string{"OSTree software updates"},
	},
	{
		MIME: "x-content/unix-software",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: ".autorun",
				}, {
					Path: "autorun",
				}, {
					Path: "autorun.sh",
				}},
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"UNIX software"},
	},
	{
		MIME: "x-content/win32-software",
		TreeMagic: []mapping.TreeMagic{
			{
				TreeMatches: []mapping.TreeMatch{{
					Path: "autorun.exe",
				}, {
					Path: "autorun.inf",
				}},
			},
		},
		SuperiorClasses: []string{"x-content/software"},
		Comments:        []string{"Windows software"},
	},
}
