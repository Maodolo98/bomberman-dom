// Imports
import router from "../../mini-framework/index.js";
import models from "./models/type.js";
import { ws } from "../fonction/socket.js";
const { createElement, addListener, removeListener, appendChildrens } = router;

// const { createElement, appendChildren } = router;



class Chat extends router.Component {
  constructor(props, stateManager) {
    super(props, stateManager);
    const resp = new models.Response().fromJSON(stateManager.state);
    this.state = {
      messages: [],
      newMessage: "",
    };
    this.state = { ...this.state, ...resp.toObject() };
  }

  handleSendMessage = () => {
    const message_input = document.getElementById("newMessage");

    if (message_input.value.trim() === "") {
      return;
    }

    const req = {
      playerId: this.state.id,
      teamId: this.state.team.id,
      nickname: this.state.nickname,
      message: {
        content: message_input.value,
      },
      type: "chat",
    };

    message_input.value = "";
    ws.send(req);
  };

  handleInputFocus = () => {
    console.log("Input focused");
    // this.props.disableControls();
  };
  disableControls() {
    removeListeners(window, "keydown", this.handleKeyDown);
}


  handleInputBlur = () => {
    console.log("Input blurred");
    // this.props.activateControls();
  };
  activateControls() {
    const player = this.stateManager.state
    if (player.life > 0) {
        addListener(window, "keydown", this.handleKeyDown);
    }
}

  generateBooleanArray(number) {
    if (number === 3) {
      return [true, true, true];
    } else if (number === 2) {
      return [true, true, false];
    } else if (number === 1) {
      return [true, false, false];
    } else {
      // Handle other cases if needed
      return [false, false, false];
    }
  }

  render() {
    const playersObj = this.props.stateManager.state.team.players;
    return createElement("div", { id: "chat" }, [
      createElement("div", { class: "chat_header" }, [
        playersObj.map((player) => {
          return createElement(
            "div",
            { class: "player", id: `${player.id}-life` },
            [
              createElement("img", {
                src: `/src/assets/avatars/${player.avatar}.svg`,
                alt: player.nickname,
              }),
              createElement("p", {}, player.nickname),
              createElement("div", { class: "player-status" }, player.status),
              createElement("div", { class: "player-life" }, [
                [true, true, true].map((life, index) => {
                  return createElement(
                    "i",
                    { class: `${life ? "bx bxs-bomb" : "bx bx-bomb"}` },
                    ""
                  );
                }),
              ]),
            ]
          );
        }),
      ]),
      createElement("div", { id: "chat_s" }),
      createElement("div", { class: "newMessage" }, [
        createElement("input", {
          id: "newMessage",
          type: "text",
          value: "",
          oninput: "",
          onfocus: this.handleInputFocus,
          onblur: this.handleInputBlur,
        }),
        createElement("input", {
          id: "ss-submit",
          type: "button",
          value: "Submit",
          onClick: () => {
            this.handleSendMessage();
          },
          onfocus: this.handleInputFocus,
          onblur: this.handleInputBlur,
        }),
      ]),
    ]);
  }
}


export function removeListeners(element) {
    if (!element._listenerId) return;
    const listeners = elementListenersMap.get(element._listenerId);
    if (listeners) {
        Object.keys(listeners).forEach(eventType => {
            const eventListeners = listeners[eventType];
            if (Array.isArray(eventListeners)) {
                eventListeners.forEach(listener => element.removeEventListener(eventType, listener));
            } else {
                element.removeEventListener(eventType, eventListeners);
            }
        });
    }
    elementListenersMap.delete(element._listenerId);
}

// WaitingRoom Component
class WaitingRoom extends router.Component {
  constructor(props, stateManager) {
    super(props);

    this.router = props.router;
    this.stateManager = stateManager;

    if (!this.stateManager.state.id) {
      this.router.navigate("/");
    }

    const resp = new models.Response().fromJSON(stateManager.state);
      this.state = { ...this.state, ...resp };
      new Chat(this, this.stateManager).render()

    this.addChatToBody(this, this.stateManager);
  }

  handleSendMessage = () => {
    console.log("clique sur serigne fallou");
    const message_input = document.getElementById("newMessage");

    if (message_input.value.trim() === "") {
      return;
    }

    this.state.id = "playing";
    const req = {
      playerId: this.state.id,
      teamId: this.state.team.id,
      nickname: this.state.nickname,
      message: {
        content: message_input.value,
      },
      type: "chat",
    };

    message_input.value = "";

    ws.send(req);
  };

  handleKeyDown = (event) => {
    const req = {
      playerId: this.state.id,
      teamId: this.state.team.id,
      nickname: this.state.nickname,
      position: {
        x: 0,
        y: 0,
      },
      type: "move",
    };
    // const move = { x: 0, y: 0 };
    switch (event.key) {
      case "ArrowUp":
        req.position.x = -1;
        break;
      case "ArrowDown":
        req.position.x = 1;
        break;
      case "ArrowLeft":
        req.position.y = -1;
        break;
      case "ArrowRight":
        req.position.y = 1;
        break;
      case " ":
        req.type = "placeBomb";
        break;
      case "new Key":
        // Handle other keys as needed
        req.type = "specific key";
        break;
      default:
        return;
    }

    // Send move to server
    ws.send(req);
  };

  componentDidMount() {
    ws.onMessage(this.onMessage.bind(this));
    this.countdown(20);
  }

  componentWillUnmount() {
    ws.onMessage(null);
  }

    chatMessage(data) {
      console.log("ffffffffffffff")
    const chat_s = document.getElementById("chat_s");
    const className =
      data.nickname === this.state.nickname ? "message_other" : "other";
    // (data.id == this.state.id) ? 'message_other' : ''}`
    // console.log(className);
    const message = createElement("div", { class: `message ${className}` }, [
      createElement("div", { class: "chat_message" }, data.message.content),
      createElement("div", { class: "message_name" }, data.nickname),
    ]);

    chat_s.appendChild(message);
  }

  onMessage(data) {
    console.log("uuuuuuuuuuuuuuuuuuuuuuuuu");
    if (data.error) {
      alert(data.error, "yyyyyyyyyyyyyyyyy");
      this.router.navigate("/");
      return;
    }
    
    
    const resp = new models.Response().fromJSON(data);
    if (data.type === "join") {
      this.setState({
        team: { ...this.state.team, players: resp.team.players },
      });
    }
    switch (resp.type) {
      case "chat":
        this.chatMessage(resp);
        return;
    case "join":
        console.log("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
        this.updateChatPlayers()
            return;
    }



    if (data.type === "playing") {
      this.setState({
        team: { ...this.state.team, state: "playing", map: resp.team.map },
      });
      this.stateManager.setState({ ...this.state });
      this.router.navigate("/game");
    }
    }

// Méthode pour mettre à jour les avatars des joueurs dans le chat
updateChatPlayers() {
  const playersObj = this.state.team.players;

  // Sélectionne le conteneur du chat où les avatars des joueurs seront affichés
  const chatHeader = document.querySelector(".chat_header");

  // Vider le chat_header avant d'ajouter les nouveaux joueurs
  chatHeader.innerHTML = "";

  // Ajout des avatars des joueurs dans le chat
  playersObj.forEach(player => {
      const playerElement = createElement("div", { class: "player", id: `${player.id}-life` }, [
          createElement("img", {
              src: `/src/assets/avatars/${player.avatar}.svg`,
              alt: player.nickname,
          }),
          createElement("p", {}, player.nickname),
          createElement("div", { class: "player-status" }, player.status),
          createElement("div", { class: "player-life" }, [
              [true, true, true].map((life, index) => {
                  return createElement(
                      "i",
                      { class: `${life ? "bx bxs-bomb" : "bx bx-bomb"}` },
                      ""
                  );
              }),
          ]),
      ]);

      chatHeader.appendChild(playerElement);
  });
}
    
    addChatToBody(props, stateManager) {
  const chatInstance = new Chat(props, stateManager);
  const chatElement = chatInstance.render();
  
  // Ajoute le chatElement directement dans le body
  document.body.appendChild(chatElement);
}


  update() {
    const rsp = new models.Response().fromJSON(this.state);

    if (rsp.type === "join") {
      const playersul = document.getElementById("players_list");
      if (playersul) {
        playersul.innerHTML = "";
        rsp.team.players.forEach((player) => {
          if (player.id !== this.state.id) {
            const li = createElement("li", { class: "player" }, [
              createElement("img", {
                class: "player-avatar",
                src: `src/assets/avatars/${player.avatar}.svg`,
              }),
              createElement("span", { class: "player-name" }, player.nickname),
            ]);
            playersul.appendChild(li);
          }
        });
      }
    }
  }

  countdown(duration) {
    const endTime = new Date().getTime() + duration * 1000;

    const updateTime = () => {
      const now = new Date().getTime();
      const distance = endTime - now;

      if (distance < 0) {
        document.getElementById("countdown").innerHTML = "";
      } else {
        const seconds = Math.floor(distance / 1000);
        document.getElementById(
          "countdown"
        ).innerHTML = `Game starts in ${seconds}`;
        requestAnimationFrame(updateTime);
      }
    };

    updateTime();
  }

  render() {
    const rsp = new models.Response().fromJSON(this.state);

    return createElement("div", { class: "waiting-room" }, [
      createElement("div", { class: "team" }, [
        createElement("h1", { class: "team-name" }, rsp.team.name || ""),
      ]),
      createElement("div", { class: "header" }, [
        createElement("div", { class: "player" }, [
          createElement("img", {
            src: `src/assets/avatars/${rsp.avatar}.svg`,
            class: "player-avatar",
          }),
        ]),
        createElement("span", { class: "players-header" }, [
          createElement(
            "h2",
            { class: "player-name" },
            `Username: ${rsp.nickname}`
          ),
          createElement("div", { class: "waiting" }, [
            createElement(
              "h3",
              { class: "players-header-title" },
              "waiting for players"
            ),
            createElement("i", { class: "bx bx-loader bx-spin" }),
          ]),
        ]),
      ]),
      createElement("div", { class: "players" }, [
        createElement(
          "ul",
          { id: "players_list", class: "list" },
          rsp.team.players.map((player) => {
            if (player.id !== this.state.id) {
              return createElement("li", { class: "player" }, [
                createElement("img", {
                  class: "player-avatar",
                  src: `src/assets/avatars/${player.avatar}.svg`,
                }),
                createElement(
                  "span",
                  { class: "player-name" },
                  player.nickname
                ),
              ]);
            }
          })
        ),
        
      ]),
      createElement("div", { id: "countdown", class: "countdown" }, ""),
    ]);
  }
  addDivToBody() {
    // Vérifie si le div avec l'id "chat" existe déjà pour éviter de l'ajouter plusieurs fois
    if (!document.getElementById("chat")) {
      const chatDiv = `
        <div id="chat">
          <div class="chat_header">
            <div class="player" id="78f09718-0ba4-4b52-85bd-02d6154b1e95-life">
              <img src="/src/assets/avatars/a.svg" alt="sedia">
              <p>sedia</p>
              <div class="player-status"></div>
              <div class="player-life">
                <i class="bx bxs-bomb"></i>
                <i class="bx bxs-bomb"></i>
                <i class="bx bxs-bomb"></i>
              </div>
            </div>
            <div class="player" id="ceb79c5a-ef75-4769-acfa-215a2225c0bc-life">
              <img src="/src/assets/avatars/b.svg" alt="anta">
              <p>anta</p>
              <div class="player-status"></div>
              <div class="player-life">
                <i class="bx bxs-bomb"></i>
                <i class="bx bxs-bomb"></i>
                <i class="bx bxs-bomb"></i>
              </div>
            </div>
          </div>
          <div id="chat_s"></div>
          <div class="newMessage">
            <input id="newMessage" type="text" value="">
            <input id="ss-submit" type="button" value="Submit">
          </div>
        </div>
      `;

      // Utilise insertAdjacentHTML pour ajouter le chatDiv à la fin du body
      document.body.insertAdjacentHTML("beforeend", chatDiv);

      document.getElementById("ss-submit").addEventListener("click", () => {
        this.handleSendMessage();
      });
    }
  }
}

export default WaitingRoom;
