export interface Job {
  id: string;
  title: string;
  company: string;
  location: string;
  salary: string; // 保持向后兼容，显示组合薪资
  aizcSalary: string; // AIZC代币薪资
  projectTokenSalary: string; // 项目代币薪资
  projectTokenStakeDuration: string; // 项目代币质押释放时间
  type: 'full-time' | 'part-time' | 'contract' | 'freelance';
  experience: string;
  skills: string[];
  description: string;
  requirements: string[];
  benefits: string[];
  postedAt: string;
  deadline?: string;
  applicants: number;
  views: number;
  isRemote: boolean;
  isUrgent: boolean;
  isFeatured: boolean;
  projectId?: string;
  project?: {
    id: string;
    name: string;
    description: string;
  };
  employer: {
    id: string;
    name: string;
    avatar: string;
    rating: number;
    verified: boolean;
  };
}

export interface Talent {
  id: string;
  name: string;
  title: string;
  avatar: string;
  location: string;
  experience: number;
  skills: string[];
  hourlyRate: string; // AIZC代币时薪
  availability: string;
  rating: number;
  completedJobs: number;
  successRate: number;
  bio: string;
  portfolio: string[];
  participatedProjects: {
    id: string;
    name: string;
    description: string;
    role: string;
    duration: string;
    status: 'completed' | 'ongoing' | 'cancelled';
  }[];
  verified: boolean;
  isOnline: boolean;
}

export interface JobApplication {
  id: string;
  jobId: string;
  applicantId: string;
  status: 'pending' | 'reviewed' | 'interviewed' | 'accepted' | 'rejected';
  appliedAt: string;
  coverLetter?: string;
  resumeUrl?: string;
  portfolioUrl?: string;
  expectedSalary?: string;
  availableFrom?: string;
}

export interface TalentContact {
  id: string;
  talentId: string;
  contactorId: string;
  message: string;
  status: 'pending' | 'accepted' | 'declined';
  createdAt: string;
}

export interface SkillCategory {
  name: string;
  nameEn: string;
  icon: any;
  count: number;
}

export interface JobFilters {
  search: string;
  category: string;
  type: string;
  location: string;
  salaryRange: string;
  experience: string;
  skills: string[];
}

export interface TalentFilters {
  search: string;
  skills: string[];
  location: string;
  experience: string;
  hourlyRate: string;
  availability: string;
}
