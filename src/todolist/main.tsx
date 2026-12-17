import { createRoot } from 'react-dom/client'
import { StrictMode } from 'react'
import TodoList from './components/TodoList'

createRoot(document.getElementById('root')!)
    .render(
        <StrictMode>
            <TodoList />
        </StrictMode>
    )
