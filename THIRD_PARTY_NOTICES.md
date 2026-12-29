# Third-party notices

CS 1.6 Highlights is licensed under the [GNU General Public License, version 3](LICENSE). It
includes or is based on the work below, which keeps its own license.

Release packages also carry the license of every Go and npm library built into them, collected by
[scripts/licenses.sh](scripts/licenses.sh).

## Game engine

The preview and the recording use [xash-cs-demo](https://github.com/kreedzcom/xash-cs-demo): MIT for
its own code, GPL-3.0 for the engine, a build of
[Xash3D FWGS](https://github.com/FWGS/xash3d-fwgs) and
[cs16-client](https://github.com/Velaron/cs16-client) (GPL-2.0 or later, with parts of Valve's
Half-Life SDK). Its
[notices](https://github.com/kreedzcom/xash-cs-demo/blob/main/THIRD_PARTY_NOTICES.md) list everything
inside, and its
[build notes](https://github.com/kreedzcom/xash-cs-demo/blob/main/engine/BUILD.md) say that the exact
source of the engine files is not published yet.

## goldsrc-demo-parser

`pkg/goldsrc/usermsg` was checked against the weapon table and kill handling of
[goldsrc-demo-parser](https://github.com/andreisonfire/goldsrc-demo-parser) by andreisonfire, which
its readme places under the MIT License. The project has no license file to copy here.

## hlviewer.js

Parts of `pkg/goldsrc` were ported from [hlviewer.js](https://github.com/skyrim/hlviewer.js).

```text
The MIT License (MIT)

Copyright (c) 2018 Stefan Stojković

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```
