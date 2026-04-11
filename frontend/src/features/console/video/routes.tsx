/**
 * 视频工作台路由配置
 */

import { RouteObject } from 'react-router-dom';
import VideoWorkbenchPage from '../VideoWorkbenchPage';
import { VideoProjectList } from '../pages/VideoProjectList';
import { VideoProjectDetail } from '../pages/VideoProjectDetail';
import { VideoProjectCreate } from '../pages/VideoProjectCreate';
import { TextToVideo } from '../pages/TextToVideo';
import { ImageToVideo } from '../pages/ImageToVideo';
import { VideoStyleTransfer } from '../pages/VideoStyleTransfer';
import { AssetLibrary } from '../pages/AssetLibrary';
import { RenderQueue } from '../pages/RenderQueue';

export const videoRoutes: RouteObject[] = [
  {
    path: 'video',
    element: <VideoWorkbenchPage />,
    children: [
      {
        path: 'projects',
        element: <VideoProjectList />,
      },
      {
        path: 'projects/new',
        element: <VideoProjectCreate />,
      },
      {
        path: 'projects/:id',
        element: <VideoProjectDetail />,
      },
      {
        path: 'ai/text-to-video',
        element: <TextToVideo />,
      },
      {
        path: 'ai/image-to-video',
        element: <ImageToVideo />,
      },
      {
        path: 'ai/style-transfer',
        element: <VideoStyleTransfer />,
      },
      {
        path: 'assets',
        element: <AssetLibrary />,
      },
      {
        path: 'render-queue',
        element: <RenderQueue />,
      },
    ],
  },
];
