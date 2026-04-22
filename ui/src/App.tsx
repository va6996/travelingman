import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { DndProvider } from 'react-dnd'
import { HTML5Backend } from 'react-dnd-html5-backend'
import { useClient } from './useClient'
import { TravelServiceV2 } from './gen/protos/v2/service_connect'
import { V2Provider } from './v2/context/V2Context'
import { AppV2 } from './v2/AppV2'
import { V2Landing } from './v2/V2Landing'
import { V2Plan } from './v2/V2Plan'
import { V2Execution } from './v2/V2Execution'
import { TemplateGallery } from './v2/TemplateGallery'
import { TemplateDetail } from './v2/TemplateDetail'
import { Playground } from './playground'

function App() {
    const v2Client = useClient(TravelServiceV2)

    return (
        <BrowserRouter>
            <Routes>
                <Route path="/v2/*" element={
                    <V2Provider client={v2Client}>
                        <AppV2 />
                    </V2Provider>
                }>
                    <Route index element={<V2Landing />} />
                    <Route path="plan" element={<V2Plan />} />
                    <Route path="plan/:executionId" element={<V2Execution />} />
                    <Route path="templates" element={<TemplateGallery />} />
                    <Route path="template/:shortCode" element={<TemplateDetail />} />
                    <Route path="playground" element={
                        <DndProvider backend={HTML5Backend}>
                            <Playground />
                        </DndProvider>
                    } />
                </Route>
                
                <Route path="/playground" element={<Navigate to="/v2/playground" replace />} />
                <Route path="/" element={<Navigate to="/v2" replace />} />
                <Route path="*" element={<Navigate to="/v2" replace />} />
            </Routes>
        </BrowserRouter>
    )
}

export default App
