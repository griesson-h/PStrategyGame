var gameGrid = [];

class Country {
  constructor(name, color, id) {
    this.name = name;
    this.color = color;
    this.id = id;
  }
  static noOne() {
    return new Country("no one", "#000000", -1);
  }
}

class Cell {
  constructor(ter, building, owner) {
    this.ter = ter;
    this.building = building;
    this.owner = owner;
  }
};

const Building = Object.freeze({
  NOTHING: 0,
  HOUSE: 1,
});

const BuildingNames = new Map([
  [Building.NOTHING, "Nothing"],
  [Building.HOUSE, "House"],
])

const Terrain = Object.freeze({
  VOID: 0,
})

const TerrainNames = new Map([
  [Building.VOID, "Void"],
])

async function refreshGrid() {
  let world = await getWorld();
  gameGrid = world.Grid;
  gridLength = world.Length;
  gridWidth = world.Width;
//  for (let i = 0; i < gridLength; ++i) {
//    gameGrid[i] = [];
//    for (let j = 0; j < gridLength; ++j) {
//      await fetch(serverURL + "/world/grid/" + i + "/" + j)
//        .then((got) => {
//          return got.json();
//        })
//        .then((cell) => {
//          gameGrid[i][j] = cell;
//        })
//    }
//  }
}

async function mousedownHandler(mouse) {
  isMouseDown = true;
  console.log(mouse);
  const buttonID = mouse.which;
  switch (buttonID) {
    case 1: {
      const X = scale(mouse.offsetX,mouse.offsetY, -1).X;
      const Y = scale(mouse.offsetX,mouse.offsetY, -1).Y;

      const row = Math.floor(Y / cellLength);
      const column = Math.floor(X / cellLength);

      highlightedCell.row = row;
      highlightedCell.column = column;

      document.getElementById("highlighted").innerText = `Cell in column ${column} in row ${row}`;
      const cellinfo = document.getElementById("cellinfo");
      cellinfo.innerHTML = `<p>Building: ${BuildingNames.get(gameGrid[column][row].Building)}</p>
                            <p>Terrain: ${TerrainNames.get(gameGrid[column][row].Terrain)}</p>`
      drawGrid();
    } break;
    case 2: {
      await middleMouseButton();
    } break;
    case 3: {
    }break;
  }
}

async function testBuildCity() {
  const req = {
    method: "PATCH",
    headers: {
      "Content-Length" : "15",
    },
    body: `{ "Building": ${Building.HOUSE} }`
  }
  await fetch(`${serverURL}/grid?X=${highlightedCell.column}&Y=${highlightedCell.row}`, req);
  await refreshGrid();
  drawGrid();
}

async function testDestroyCity() {
  const req = {
    method: "PATCH",
    headers: {
      "Content-Length" : "15",
    },
    body: `{ "Building": ${Building.NOTHING} }`
  }
  await fetch(`${serverURL}/grid?X=${highlightedCell.column}&Y=${highlightedCell.row}`, req);
  await refreshGrid();
  drawGrid();
}
