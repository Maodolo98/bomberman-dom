// Imports
import router from "../../mini-framework/index.js";
import { ws } from "../fonction/socket.js";
import models from "./models/type.js";

const { createElement } = router;

// Home Component
class Home extends router.Component {
    constructor(props, stateManager) {
        super(props);
        this.router = props.router;
        this.stateManager = stateManager;

        this.state = {
            avatar: "",
            bomb: null,
            id: "",
            life: 0,
            message: null,
            new_position: { x: 0, y: 0 },
            nickname: "",
            position: { x: 0, y: 0 },
            power: "",
            team: { id: "", name: "", map: [], players: [] },
        };
    }

    componentDidMount() {
        ws.onMessage(this.onMessage.bind(this));
    }

    componentWillUnmount() {
        ws.onMessage(null);
    }

    joinRoom(element) {
        const input = document.getElementById('newPlayerInput');
        const joinButton = document.getElementById('join');
        
        input.setAttribute('disabled', 'disabled');
        joinButton.setAttribute('disabled', 'disabled');

        const nickname = input.value.trim();
        if (!nickname) {
            alert('Please enter a nickname');
            input.removeAttribute('disabled');
            joinButton.removeAttribute('disabled');
            return;
        }

        this.setState({ nickname });
        ws.send({ type: 'join', nickname });
    }

    onMessage(data) {
        if (data.error) {
            let inputElement = document.querySelector('input');
            let joinElement = document.getElementById('join');

            if (inputElement && inputElement.hasAttribute('disabled')) {
                inputElement.removeAttribute('disabled');
            }

            if (joinElement && joinElement.hasAttribute('disabled')) {
                joinElement.removeAttribute('disabled');
            }

            alert(data.error);
            return;
        }

        const game = new models.Response();
        game.fromJSON(data);
        this.setState({ ...game.toObject() });
        this.stateManager.setState({ ...game.toObject() });

        if (this.state.team.id && this.state.id) {
            this.router.navigate('/waiting-room');
        }
    }

    render() {
        return createElement('div', { class: 'game' }, [
            createElement('h1', { class: 'title' }, 'Welcome to Bomberman Tournament'),
            createElement('div', { class: 'box' }, [
                createElement('input', {
                    class: 'new-nickname',
                    type: 'text',
                    id: 'newPlayerInput',
                    placeholder: 'Choose a nickname',
                    value: '',
                }),
                createElement('button', { onclick: (element) => { this.joinRoom(element) }, id: "join" }, 'Join Room')
            ])
        ]);
    }
}
import WaitingRoom from "./room-waiting.js";
import Game from "./bomber.js";

// Exports
export default {
    Home,
    WaitingRoom,
    Game
};
