canvas = document.getElementById("gamec");
ctx = canvas.getContext("2d");

serverURL = "http://localhost:6969"

//const gridLength = canvas.width / 50;
var gridLength = 16;
var gridWidth = 16;
var cellLength = 50;
let isMouseDown = true;
let highlightedCell = {
  row: -1,
  column: -1,
};

function parseCookie() {
  const cookie = document.cookie;
  let parseFailed = false;
  if (cookie === "") parseFailed = true;
  if (cookie.endsWith("form/")) {
    parseFailed = true;
  }
  if (parseFailed) {
    window.location.replace("./index.html")
    return;
  };
  serverURL = "http://" + cookie.slice(cookie.startsWith("form/http://") ? 13 : 5, cookie.endsWith("/") ? cookie.length - 1 : cookie.length);
  console.log(serverURL);
}


(async () => {
  parseCookie();
  canvas.addEventListener("wheel", wheelHandler);
  canvas.addEventListener("mouseup", () => {isMouseDown = false;});
  canvas.addEventListener("mouseout", () => {isMouseDown = false;});
  canvas.addEventListener("mousedown", mousedownHandler);

  ctx.imageSmoothingEnabled = false;
  initCanvas();
  await refreshGrid();
  //gameGrid[2][2] = new Cell(Terrain.VOID, Building.HOUSE, new Country("me", "#FF22FF", 0));
  //gameGrid[2][1] = new Cell(Terrain.VOID, Building.HOUSE, new Country("me", "#FF22FF", 0));
  //gameGrid[1][1] = new Cell(Terrain.VOID, Building.HOUSE, new Country("me", "#FF22FF", 0));
  //gameGrid[1][2] = new Cell(Terrain.VOID, Building.NOTHING, new Country("me", "#FF22FF", 0));
  //gameGrid[0][2] = new Cell(Terrain.VOID, Building.HOUSE, new Country("me", "#FF22FF", 0));
  drawGrid();
})();
