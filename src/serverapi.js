async function getWorld() {
  const req = {
    method: "GET",
    headers: {"authorization": "Basic " + auth},
  }
  let world = await fetch(serverURL + "/world", req)
                    .then((got) => {
                      if (got.status == 401) {
                        eraseCookie(`PSG-User-${serverURL}`);
                        window.location.replace("./login.html");
                        return;
                      }
                      if (got.status != 200) {
                        console.log("something went wrong while requesting server");
                        console.log(res.status, res.statusText, res.body);
                        return;
                      }
                      return got.json()
                    })
  console.log(world);
  return world;
}

async function logout() {
  const req = {
    method: "DELETE",
    headers: {"authorization": "Basic " + auth},
  }
  await fetch(serverURL + "/session", req)
        .then((res) => {
          if (res.status == 401) {
            eraseCookie(`PSG-User-${serverURL}`);
            window.location.replace("./login.html");
            return;
          }
          if (res.status != 200) {
            console.log("something went wrong while logging out");
            console.log(res.status, res.statusText, res.body);
            return;
          }
          eraseCookie(`PSG-User-${serverURL}`);
          window.location.replace("./login.html");
        })
}

