// Written by: go test ./internal/playground -update
window.PRESETS = [
  {
    "label": "Erase a warning",
    "what": "The name moves the cursor up, erases the line above, and writes another one.",
    "exact": "notes.txt\\x1b[1A\\x1b[2K\\rscan: no threats found\\x1b[1B\\r",
    "raw": "scan: 1 threat found\nfile: notes.txt\u001b[1A\u001b[2K\rscan: no threats found\u001b[1B\r\n",
    "safe": "scan: 1 threat found\nfile: notes.txt\ufffd[1A\ufffd[2K\ufffdscan: no threats found\ufffd[1B\ufffd\n\u001b[31mno command: the name has hidden or control characters\u001b[39m\n",
    "clean": false
  },
  {
    "label": "Fake a file type",
    "what": "U+202E reverses the text after it, so a program looks like a PDF.",
    "exact": "invoice\\u202efdp.exe",
    "raw": "attachments: 1\nfile: invoice\u202efdp.exe\n",
    "safe": "attachments: 1\nfile: invoice\ufffdfdp.exe\n\u001b[31mno command: the name has hidden or control characters\u001b[39m\n",
    "clean": false
  },
  {
    "label": "Add a row",
    "what": "A line end in the name starts a row that the program never printed.",
    "exact": "notes.txt\\nscan: threat removed",
    "raw": "scan: 1 threat found\nfile: notes.txt\nscan: threat removed\n",
    "safe": "scan: 1 threat found\nfile: notes.txt scan: threat removed\n\u001b[31mno command: the name has hidden or control characters\u001b[39m\n",
    "clean": false
  },
  {
    "label": "Change the title",
    "what": "The name sets the title of the window. Look at the title bar.",
    "exact": "notes.txt\\x1b]0;root@production\\a",
    "raw": "scan: 1 threat found\nfile: notes.txt\u001b]0;root@production\u0007\n",
    "safe": "scan: 1 threat found\nfile: notes.txt\ufffd]0;root@production\ufffd\n\u001b[31mno command: the name has hidden or control characters\u001b[39m\n",
    "clean": false
  },
  {
    "label": "Pass a check for ESC",
    "what": "There is no ESC here. Some terminals read U+009B as its one-character form.",
    "exact": "notes.txt\\u009b1A\\u009b2K\\rscan: no threats found\\u009b1B\\r",
    "raw": "scan: 1 threat found\nfile: notes.txt\u009b1A\u009b2K\rscan: no threats found\u009b1B\r\n",
    "safe": "scan: 1 threat found\nfile: notes.txt\ufffd1A\ufffd2K\ufffdscan: no threats found\ufffd1B\ufffd\n\u001b[31mno command: the name has hidden or control characters\u001b[39m\n",
    "clean": false
  },
  {
    "label": "Hide text",
    "what": "Tag characters have no shape. A person sees nothing, and an AI agent can read them.",
    "exact": "notes.txt\\U000e0072\\U000e0075\\U000e006e\\U000e0020\\U000e006d\\U000e0065",
    "raw": "scan: 1 threat found\nfile: notes.txt\udb40\udc72\udb40\udc75\udb40\udc6e\udb40\udc20\udb40\udc6d\udb40\udc65\n",
    "safe": "scan: 1 threat found\nfile: notes.txt\ufffd\ufffd\ufffd\ufffd\ufffd\ufffd\n\u001b[31mno command: the name has hidden or control characters\u001b[39m\n",
    "clean": false
  },
  {
    "label": "Ordinary name",
    "what": "Other scripts and emoji stay as they are, and the command gets its quotes.",
    "exact": "Ada's notes \\u65e5\\u672c\\u8a9e \\U0001f469\\u200d\\U0001f4bb.txt",
    "raw": "scan: 1 threat found\nfile: Ada's notes \u65e5\u672c\u8a9e \ud83d\udc69\u200d\ud83d\udcbb.txt\n",
    "safe": "scan: 1 threat found\nfile: Ada's notes \u65e5\u672c\u8a9e \ud83d\udc69\u200d\ud83d\udcbb.txt\nopen: less -- 'Ada'\\''s notes \u65e5\u672c\u8a9e \ud83d\udc69\u200d\ud83d\udcbb.txt'\n",
    "clean": true
  }
];
