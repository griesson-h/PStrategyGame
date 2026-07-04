const players_list = document.getElementById("players-online");
const server_short_url = readCookie("PSG-server-url")
const server_url   = "http://" + server_short_url;
const auth         = readCookie(`PSG-User-${server_short_url}`);
const mp           = document.getElementById("musicPlayer");

async function update() {
  const req = {
    method: "GET",
    headers: {"authorization": "Basic " + auth},
  }
  const players = await fetch(server_url + "/sessions", req)
                        .then((got) => {
                          if (got.status == 401) {
                            window.location.href = "./login.html";
                            return;
                          }
                          if (got.status != 200) {
                            console.log("somthing went wrong while trying to connect to the server");
                            return;
                          }
                          return got.json();
                        })
                        .catch((err) => {
                          console.log("cannot obtain player list:", err);
                        })
  if (players == undefined) return;
  
  console.log(players);

  players_list.innerHTML = "";

  players.sort((a, b) => a.Name.localeCompare(b.Name));
  for (let i = 0; i < players.length; i++) {
    players_list.innerHTML += `<li>${players[i].Name}</li>`
  }

  await fetch(`${server_url}`, {
          method: "OPTIONS"
        })
        .then(res => {
          if (res.headers.get("PSG-Game-State") != "preparing") {
            askServerWhereToGo();
          }
        })
        .catch(err => {
          console.log("error while trying to reach the server:", err);
        })
}

function play() {
  const b = document.getElementById("playButton");
  if (mp.paused) {
    mp.play();
    b.innerText = "Mute music";
  } else {
    mp.pause();
    b.innerText = "Play music";
  }
}


(() => {
  update();
  setInterval(update, 3000);
  mp.autoplay = true
  mp.loop     = true;
})()
