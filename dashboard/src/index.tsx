/* @refresh reload */
import { render } from '@solidjs/web'
import App from './App'
import { fadeOutClosedLayers } from './libs/motion/leave'
import '@unocss/reset/tailwind-compat.css'
import './global.css'
import './animate.css'
import 'virtual:uno.css'

fadeOutClosedLayers()
render(() => <App />, document.getElementById('root')!)
