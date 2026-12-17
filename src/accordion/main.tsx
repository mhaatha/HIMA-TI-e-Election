import { createRoot } from 'react-dom/client'
import { StrictMode } from 'react'
import Accordion from './components/Accordion'

createRoot(document.getElementById('root')!)
    .render(
        <StrictMode>
            <Accordion />
        </StrictMode>
    )
