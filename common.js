
// stolen from https://www.quirksmode.org/js/cookies.html
function createCookie(name,value,days) {
	if (days) {
		var date = new Date();
		date.setTime(date.getTime()+(days*24*60*60*1000));
		var expires = "; expires="+date.toGMTString();
	}
	else var expires = "";
	document.cookie = name+"="+value+expires+"; path=/";
}

// stolen from https://www.quirksmode.org/js/cookies.html
function readCookie(name) {
	var nameEQ = name + "=";
	var ca = document.cookie.split(';');
	for(var i=0;i < ca.length;i++) {
		var c = ca[i];
		while (c.charAt(0)==' ') c = c.substring(1,c.length);
		if (c.indexOf(nameEQ) == 0) return c.substring(nameEQ.length,c.length);
	}
	return null;
}

// stolen from https://www.quirksmode.org/js/cookies.html
function eraseCookie(name) {
	createCookie(name,"",-1);
}

async function askServerWhereToGo() {
  //window.location.href = "./game.html";
  const server = readCookie("PSG-server-url");
  if (server === null || server === "") {
    window.location.replace("./index.html")
  }
  await fetch(`http://${server}`, {
          method: "OPTIONS"
        })
        .then(res => {
          console.log(res.headers);
          switch (res.headers.get("PSG-Game-State")) {
            case "preparing":
              window.location.href = "./lobby.html"
              break;
            case "game":
              window.location.href = "./game.html"
              break;
            case "wait":
              window.location.href = "./wait.html"
              break;
            default: console.log("the server is trolling huh")
          }
        })
        .catch(err => {
          console.log("error while trying to reach the server:", err);
        })
}

