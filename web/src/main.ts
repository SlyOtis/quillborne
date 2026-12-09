import { mount } from 'svelte'
import 'normalize.css'
import './app.css'
import App from './App.svelte'
import { getTheme, setTheme } from './lib/dialogs/theme'

setTheme(getTheme())

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
