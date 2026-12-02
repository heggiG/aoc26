const readline = require("readline");

const rl = readline.createInterface({
  input: process.stdin,
  output: process.stdout,
  terminal: false,
});

const map = new Map();
console.log("GO");
rl.on("line", (line) => {
  if (!map.has(line)) {
    map.set(line, 1);
  } else {
    map.set(line, map.get(line) + 1);
  }
});

rl.on("close", () => {
  let sorted = Array.from(map)
    .sort((a, b) => b[1] - a[1])
    .map((a) => +a[0]);
  console.log(sorted[0] * sorted[1] * sorted[2]);
  console.log(sorted.at(-1) * sorted.at(-2) * sorted.at(-3));
});
