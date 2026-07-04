const Zoom = {
  zoom: 1,
  X: 0,
  Y: 0
}

function updateZoomDebugInfo() {
  const zoom = document.getElementById("zoom");
  const zoomx = document.getElementById("zoomx");
  const zoomy = document.getElementById("zoomy");

  zoom.innerText = "Zoom: " + Zoom.zoom;
  zoomx.innerText = "ZoomX: " + Zoom.X;
  zoomy.innerText = "ZoomY: " + Zoom.Y;
}

const Sprites = new Map([
  [Building.NOTHING, ""],
  [Building.HOUSE, "assets/house.webp"],
])

function scale(x, y, exp = 1) {
  return {
    // see scale matrix - it makes sense i promise
    X: x * Math.pow(Zoom.zoom, exp) + Zoom.X * (1 - Math.pow(Zoom.zoom, exp)),
    Y: y * Math.pow(Zoom.zoom, exp) + Zoom.Y * (1 - Math.pow(Zoom.zoom, exp)),
  };
}

function initCanvas() {
  Zoom.X =  canvas.width/2;
  Zoom.Y =  canvas.height/2;
}

function getCountryColor(id ) {
  return "#000000";
}

function drawOwnedCell(modCellLength, X0, Y0, cell, column, row) {
  ctx.moveTo(X0, Y0);
  
  ctx.beginPath();
  let cell2 = gameGrid.at(column-1);
  if (cell2)
    cell2 = cell2.at(row)
  if (cell2 && cell2.owner.id === cell.owner.id) {
    ctx.strokeStyle = Country.noOne().color;
    ctx.lineWidth = 1;
  }
  else {
    ctx.strokeStyle = cell.owner.color;
    ctx.lineWidth = 5;
  }
  ctx.lineTo(X0 + modCellLength, Y0);                 // ‾
  ctx.closePath();

  ctx.beginPath();
  cell2 = gameGrid.at(column);
  if (cell2)
    cell2 = cell2.at(row + 1);
  if (cell2 && cell2.owner.id === cell.owner.id) {
    ctx.lineWidth = 1;
    ctx.strokeStyle = Country.noOne().color;
  }
  else {
    ctx.lineWidth = 5;
    ctx.strokeStyle = cell.owner.color;
  }
  ctx.lineTo(X0 + modCellLength, Y0 + modCellLength); //  |
  ctx.closePath();

  ctx.beginPath();
  cell2 = gameGrid.at(column+1);
  if (cell2)
    cell2 = cell2.at(row);
  if (cell2 && cell2.owner.id === cell.owner.id) {
    ctx.lineWidth = 1;
    ctx.strokeStyle = Country.noOne().color;
    ctx.lineTo(X0, Y0 + modCellLength);
  }
  else {
    ctx.lineWidth = 5;
    ctx.strokeStyle = cell.owner.color;
  }
  ctx.lineTo(X0, Y0 + modCellLength);                 // _
  ctx.closePath();

  ctx.beginPath();
  cell2 = gameGrid.at(column);
  if (cell2)
    cell2 = cell2.at(row - 1);
  if (cell2 && cell2.owner.id === cell.owner.id) {
    ctx.lineWidth = 1;
    ctx.strokeStyle = Country.noOne().color;
  }
  else {
    ctx.lineWidth = 5;
    ctx.strokeStyle = cell.owner.color;
  }
  ctx.lineTo(X0, Y0);                                 //|
  ctx.closePath();


  ctx.fillStyle = cell.owner.color + "44";
  ctx.fillRect(X0, Y0, modCellLength, modCellLength);
}

function drawGrid() {
  ctx.clearRect(0,0, canvas.width, canvas.height);
  ctx.strokeStyle = "black";
  gameGrid.forEach((columnArr, column) => {
    columnArr.forEach((cell, row) => {
      modCellLength = cellLength * Zoom.zoom;
      const X0 = scale(cellLength * column, cellLength * row).X;
      const Y0 = scale(cellLength * column, cellLength * row).Y;
      if (X0 + modCellLength < 0 || X0 + modCellLength > canvas.length
       || Y0 + modCellLength < 0 || Y0                 > canvas.height)
        return;

      const sprite = new Image();

      // TODO: do the borders normally
      ctx.beginPath();
      //ctx.strokeStyle = cell.owner.color;
      //console.log(column, " ", row, " ", getCountryColor(cell.Owner));
      //ctx.lineWidth = cell.owner.id === -1 ? 1 : 5;

      sprite.src = Sprites.get(cell.Building);

      ctx.drawImage(sprite, X0, Y0, modCellLength, modCellLength);
      //if (!((row == 1 || row == -1)&& column == 1)) return;

      //if (cell.owner.id !== -1)
        //drawOwnedCell(modCellLength, X0, Y0, cell, column, row)
      //else {
        ctx.beginPath();
        ctx.moveTo(X0, Y0);
        ctx.lineTo(X0 + modCellLength, Y0);                 // ‾
        ctx.lineTo(X0 + modCellLength, Y0 + modCellLength); //  |
        ctx.lineTo(X0, Y0 + modCellLength);                 // _
        ctx.lineTo(X0, Y0);                                 //|
        ctx.stroke();
        ctx.closePath();
      //}

      if (row === highlightedCell.row && column === highlightedCell.column) {
        ctx.fillStyle = "#449944"
        ctx.globalAlpha = 0.3
        ctx.fillRect(X0, Y0, modCellLength, modCellLength);
        ctx.globalAlpha = 1;
      } else if (cell.Owner !== -1) {
        ctx.fillStyle = getCountryColor(cell.Owner);
        ctx.globalAlpha = 0.3;
        ctx.fillRect(X0, Y0, modCellLength, modCellLength);
        ctx.globalAlpha = 1;
      }
    })
  })
}


async function middleMouseButton() {
  const moveHandler = function () {
    return new Promise((resolve) => {
      const listener = (pos) => {
        canvas.onmousemove = () => {};
        let X = pos.movementX;
        let Y = pos.movementY;

        Zoom.X -= X * 4.5 / Math.pow(Zoom.zoom, 2);
        Zoom.Y -= Y * 4.5 / Math.pow(Zoom.zoom, 2);

        if (Zoom.X < 0)
          Zoom.X = 0
        else if (Zoom.X > canvas.width)
          Zoom.X = canvas.width;
        if (Zoom.Y < 0)
          Zoom.Y = 0
        else if (Zoom.Y > canvas.height)
          Zoom.Y = canvas.height;

        //console.log(pos)

        //console.log(Zoom.posX, " ", Zoom.posY);
        updateZoomDebugInfo();
        drawGrid();
        resolve();
      }
      canvas.onmousemove = listener
    })
  };
  while (isMouseDown) {
    await moveHandler()
  }
}

function wheelHandler(wheel) {
  //let X = scale(wheel.offsetX, wheel.offsetY, -1).X;
  //let Y = scale(wheel.offsetX, wheel.offsetY, -1).Y;
  let X = scale(wheel.offsetX, wheel.offsetY, -1).X;
  let Y = scale(wheel.offsetX, wheel.offsetY, -1).Y;
  if (X <= 0) X = 0;
  else if (X >= canvas.width) X = 0;
  if (Y <= 0) Y = 0;
  else if (Y >= canvas.height) Y = 0;

  const direction = Math.sign(wheel.wheelDeltaY)

  //console.log(Zoom.zoom, " ", Zoom.X, " ", Zoom.Y);
  if (direction == 1 && Zoom.zoom >= 3) return;
  if (direction == -1 && Zoom.zoom <= 1) return;
  
  Zoom.X = X;
  Zoom.Y = Y;
  Zoom.zoom *= Math.pow(1.2, direction);

  updateZoomDebugInfo();
  drawGrid();
}
