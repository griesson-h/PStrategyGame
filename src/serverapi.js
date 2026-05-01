async function getWorld() {
  let world = await fetch(serverURL + "/world")
                    .then((got) => {return got.json()})
  return world;
}

