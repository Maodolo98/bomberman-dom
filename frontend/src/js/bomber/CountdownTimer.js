// CountdownTimer.js
import router from "../../mini-framework/index.js";

class CountdownTimer extends router.Component {
    constructor(props) {
        super(props);
        this.TIME_LIMIT = props.timeLimit || 10;
        this.timePassed = 0;
        this.timeLeft = this.TIME_LIMIT;
        this.timerInterval = null;
    }

    startTimer() {
        this.timePassed = 0;
        this.timeLeft = this.TIME_LIMIT;
        this.updateDisplay();

        this.timerInterval = setInterval(() => {
            this.timePassed += 1;
            this.timeLeft = this.TIME_LIMIT - this.timePassed;
            this.updateDisplay();

            if (this.timeLeft <= 0) {
                clearInterval(this.timerInterval);
            }
        }, 1000);
    }

    updateDisplay() {
        const timerElement = document.getElementById(this.props.elementId);
        if (timerElement) {
            timerElement.innerHTML = this.formatTime(this.timeLeft);
        }
    }

    formatTime(time) {
        const minutes = Math.floor(time / 60);
        let seconds = time % 60;

        if (seconds < 10) {
            seconds = `0${seconds}`;
        }

        return `${minutes}:${seconds}`;
    }

    render() {
        return router.createElement('div', { id: this.props.elementId, class: 'countdown-timer' });
    }
}

export default CountdownTimer;
