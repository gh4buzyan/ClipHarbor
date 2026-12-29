import * as R from "resedit";
import fs from "node:fs";
const exe = R.NtExecutable.from(fs.readFileSync(process.argv[2]));
const res = R.NtExecutableResource.from(exe);
const icon = R.Data.IconFile.from(fs.readFileSync("ClipHarbor.ico"));
R.Resource.IconGroupEntry.replaceIconsForResource(
  res.entries,
  101,
  1033,
  icon.icons.map((item) => item.data),
);
res.outputResource(exe);
fs.writeFileSync("ClipHarbor-3.0.exe", Buffer.from(exe.generate()));
