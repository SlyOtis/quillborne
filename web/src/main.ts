import { mount } from 'svelte'
import 'normalize.css'
import '@nimling/marblocks/dist/svelte/style.css'
import './app.css'
import { registerBlockEditView, registerBlockView } from '@nimling/marblocks/svelte'
import App from './App.svelte'
import HtmlView from './components/ui/HtmlView.svelte'
import MapView from './components/ui/MapView.svelte'
import { getTheme, setTheme } from './lib/dialogs/theme'

setTheme(getTheme())

registerBlockView({ type: 'html', component: HtmlView })
registerBlockEditView({ type: 'html', component: HtmlView })
registerBlockView({ type: 'map', component: MapView })
registerBlockEditView({ type: 'map', component: MapView })

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
