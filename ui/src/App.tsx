import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { useClient } from './useClient'
import { TravelServiceV2 } from './gen/protos/v2/service_connect'
import { V2Provider } from './v2/context/V2Context'
import { AppV2 } from './v2/AppV2'
import { V2Landing } from './v2/V2Landing'
import { V2Plan } from './v2/V2Plan'
import { V2Execution } from './v2/V2Execution'
import { TemplateGallery } from './v2/TemplateGallery'
import { TemplateDetail } from './v2/TemplateDetail'
import LegacyApp from './LegacyApp'

function App() {
    const v2Client = useClient(TravelServiceV2)

    return (
        <BrowserRouter>
            <Routes>
                {/* V1 Legacy App */}
                <Route path="/" element={<LegacyApp />} />
                
                {/* V2 Routes */}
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
                </Route>
                
                {/* Redirect unknown routes to V1 */}
                <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
        </BrowserRouter>
    )
}

export default App
