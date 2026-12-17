import { createRoot } from 'react-dom/client'
import { StrictMode } from 'react'
import Alert from './components/Alert'
import Toolbar from './components/Toolbar'

createRoot(document.getElementById('root')!)
    .render(
        <StrictMode>
            <Alert />

            <Toolbar onClick={(e) => {
                console.log(e)
                e.stopPropagation()
                alert("You clicked me! 1")
            }}/>
        </StrictMode>
    )
