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
  // TODO: чтоб начиналось с 12 клетками видно и приближать до 8 или 6 клеток
  let world = await getWorld();
  gameGrid = world.Grid;
  gridLength = world.GridLength;
  gridWidth = world.GridWidth;
  cellLength = canvas.height / gridLength;
  //gridPixelsLength = gridLength * cellLength;
  //gridPixelsWidth = gridWidth * cellLength;
  //console.log(gridLength, " ", gridWidth);
  //console.log(gridWidth * cellLength, " ", gridLength * cellLength)
  //console.log(gridPixelsLength, " ", gridPixelsWidth);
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
  //console.log(mouse);
  const buttonID = mouse.which;
  switch (buttonID) {
    case 1: {
      const X = scale(mouse.offsetX,mouse.offsetY, -1).X;
      const Y = scale(mouse.offsetX,mouse.offsetY, -1).Y;

      const row = Math.floor(Y / cellLength);
      const column = Math.floor(X / cellLength);

      if (row    <  0 || row    >= gridWidth
       || column <  0 || column >= gridLength)
        return;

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
  gameGrid[highlightedCell.column][highlightedCell.row].Building = Building.HOUSE;
  drawGrid();
  await fetch(`${serverURL}/grid?X=${highlightedCell.column}&Y=${highlightedCell.row}`, req);
  await refreshGrid();
}

async function testDestroyCity() {
  const req = {
    method: "PATCH",
    headers: {
      "Content-Length" : "15",
    },
    body: `{ "Building": ${Building.NOTHING} }`
  }
  gameGrid[highlightedCell.column][highlightedCell.row].Building = Building.NOTHING;
  drawGrid();
  await fetch(`${serverURL}/grid?X=${highlightedCell.column}&Y=${highlightedCell.row}`, req);
  await refreshGrid();
}

