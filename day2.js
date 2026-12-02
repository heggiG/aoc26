const readline = require("readline");

const rl = readline.createInterface({
  input: process.stdin,
  output: process.stdout,
  terminal: false,
});

const lines = [];

rl.on("line", (line) => {
  lines.push(line);
});

// const input = "ooybrovvorvbvrvbobbybovorvyvvbbrrbboobovvvyvbvvvvvyovyoboboyoobobvovyrrybvvobvyvvobryovyvyooovyybvooyyobyorvvvvovoyvvbboyyoobrvrvobryrvooooyvroyoryvbbobbryvrbvbvvovroboyyyrbyoovrvvvyovbyvvobovbvbvrovorbrvyovovybyvvyovvbvrbbybvoovooobvyvbvoovroyvbvbrvvorbyovrbyvbyyvborrooboovyyyybyvvyovvovoorooyovvbbyyvyyvvrvbbvvbyyyryvyoyvvvvyvbvvyorrovvvyovovbyroobvryovvbbvovoobvrvvobbbroyvvooyrovyyvobbboovbovvyobvrovvbvbvbvovoborybybobvyboyryrovrovboovbvybvvbvovobvyyyovrvvboboyyvvrorbrbbrrovvyvyyroyrrvovrbvyvoooovyboovryvvoybrvvobbvobyoooobbbvrobvyyyvvvvyvvyybvoyoyovorooovovrvyvbvvvoyrooovbboyovryrvboyvvbrbvovbyyoyovvyvvyobvvyovyvvvvbvvyrovvobyvobrbvrvbyybbyvyvovyyyorvbovyyvbvoroyorbboyrobvroyovvyyrovvovorvvyvoyoovovvybobovrvvovorborvvryrbvvryyvvvrybybvoyvyovybyvyrboyyvrrbvvrovvorvrvybbbyvobbrovvvvvrvvbvrboyryryoovrovyooybyorrooorovyyvbvyobovyvovvoooyoyvvvvobvvvvvvobvyybbbyvyyyvoovvyyvbbrbybbvoyvrooobvorbooobrvvorbvbovroyvrvvbvvbvbrr"

rl.on("close", () => {
  const input = lines[0];

  const robot = "roygbvroygbv".split("");
  let current = 0;
  let sum = 0;
  let previous = 0;

  for (const c of input.split("")) {
    while (robot[current] != c) {
      current++;
    }
    if (current === previous) {
      sum += 6;
    } else {
      sum = sum + (current - previous);
    }
    current = current % 6;
    previous = current;
  }

  console.log("Part 1:", sum);

  let sorted = input
    .split("")
    .map((c) => {
      switch (c) {
        case "r":
          return 0;
        case "o":
          return 5;
        case "y":
          return 4;
        case "g":
          return 3;
        case "b":
          return 2;
        case "v":
          return 1;
      }
    })
    .sort()
    .reduce((p, c, i, arr) => {
      if (i === 1) {
        p = p + 6;
      }
      if (arr[i] === arr[i - 1]) {
        return p + 6;
      }
      return p + (6 - (arr[i] - arr[i - 1]));
    });

  console.log("Part 2:", sorted);
});
