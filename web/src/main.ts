import { mount } from 'svelte'
import 'normalize.css'
import '@nimling/marblocks/dist/svelte/style.css'
import './app.css'
import { loadBlockPlugins as loadCoreBlockPlugins, loadFormats as loadCoreFormats } from '@nimling/marblocks/core'
import { loadBlockPlugins, loadBlockViews, loadFormats, registerBlockEditView, registerBlockView } from '@nimling/marblocks/svelte'
import {
  loadBlockPlugins as loadReaderBlockPlugins,
  loadBlockViews as loadReaderBlockViews,
  loadFormats as loadReaderFormats,
  registerBlockView as registerReaderBlockView
} from '@nimling/marblocks/svelte/reader'
import App from './App.svelte'
import HtmlView from './components/ui/HtmlView.svelte'
import MapView from './components/ui/MapView.svelte'
import { getTheme, setTheme } from './lib/dialogs/theme'

setTheme(getTheme())

const plugins = [
  () => import('@nimling/marblocks/plugins/containers'),
  () => import('@nimling/marblocks/plugins/media'),
  () => import('@nimling/marblocks/plugins/data')
]
const views = [
  () => import('@nimling/marblocks/plugins/containers/svelte'),
  () => import('@nimling/marblocks/plugins/media/svelte'),
  () => import('@nimling/marblocks/plugins/data/svelte')
]
const formats = [() => import('@nimling/marblocks/formats/markdown')]

async function boot() {
  await Promise.all([loadCoreBlockPlugins(plugins), loadBlockPlugins(plugins), loadReaderBlockPlugins(plugins)])
  await Promise.all([loadBlockViews(views), loadReaderBlockViews(views)])
  await Promise.all([loadCoreFormats(formats), loadFormats(formats), loadReaderFormats(formats)])

  registerBlockView({ type: 'html', component: HtmlView })
  registerBlockEditView({ type: 'html', component: HtmlView })
  registerBlockView({ type: 'map', component: MapView })
  registerBlockEditView({ type: 'map', component: MapView })
  registerReaderBlockView({ type: 'html', component: HtmlView })
  registerReaderBlockView({ type: 'map', component: MapView })

  return mount(App, {
    target: document.getElementById('app')!,
  })
}

const app = await boot()

export default app
