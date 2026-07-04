canvas = document.getElementById("gamec");
ctx = canvas.getContext("2d");

serverURL = "http://localhost:6969"
var auth  = ""

//const gridLength = canvas.width / 50;
var gridLength       = 16;
var gridWidth        = 16;
var gridPixelsLength = 0;
var gridPixelsWidth  = 0;
var cellLength       = 25;
let isMouseDown      = true;
let highlightedCell  = {
  row: -1,
  column: -1,
};

function parseCookie() {
  const url = readCookie("PSG-server-url");
  const authc = readCookie("PSG-User-"+url);
  if (authc === null || authc === "") {
    window.location.replace("./login.html");
    return;
  }
  if (url === null) {
    window.location.replace("./index.html")
    return;
  };
  serverURL = "http://" + url.slice(url.startsWith("http://") ? 7 : 0, url.endsWith("/") ? url.length - 1 : url.length);
  auth      = authc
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
