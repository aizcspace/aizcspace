import { useParams } from 'react-router-dom';
import { PostDetail } from '../components/PostDetail';

export default function PostDetailPage() {
  const { id } = useParams<{ id: string }>();

  if (!id) {
    return <div>Post ID is required</div>;
  }

  return (
    <div className="container mx-auto p-6">
      <PostDetail />
    </div>
  );
}
