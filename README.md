# MFID

MFID is a tool for multi-file identification.

## Spec

MFID implements the "treemagic" component of freedesktop.org's [Shared MIME-info specification](https://specifications.freedesktop.org/shared-mime-info/0.21/ar01s02.html).

The relevant part of the spec is:

`treemagic` elements contain a list of `treematch` elements, any of which may match, and an optional `priority` attribute for all of the contained rules. The default priority value is 50, and the maximum is 100.

Each treematch element has a number of attributes:

| Attribute | Required? | Value |
| --- | ---| --- |
| `path` | Yes | A path that must be present on the mounted volume/filesystem. The path is interpreted as a relative path starting at the root of the tested volume/filesystem |
| `type` | No | The type of path. Possible values: file, directory, link |
| `match-case` | No | Whether path should be matched case-sensitively. Possible values: true, false |
| `executable` | No | Whether the file must be executable. Possible values: true, false |
| `non-empty` | No | Whether the directory must be non-empty. Possible values: true, false |
| `mimetype` | No | The mimetype for the file at path |

treematch elements can be nested, meaning that both the outer and the inner treematch must be satisfied for a "match".

## Example

```xml
<mime-type type="x-content/video-dvd">
  <!-- http://en.wikipedia.org/wiki/DVD-Video -->
  <comment>Video DVD</comment>
  <treemagic>
    <treematch path="VIDEO_TS/VIDEO_TS.IFO" type="file" />
    <treematch path="VIDEO_TS/VIDEO_TS.IFO;1" type="file" />
    <treematch path="VIDEO_TS.IFO" type="file" />
    <treematch path="VIDEO_TS.IFO;1" type="file" />
  </treemagic>
  </mime-type>
```