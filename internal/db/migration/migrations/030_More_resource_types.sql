-- Paintings and cross-controller levels, which the server recognises but couldn't store
ALTER TYPE resource_type ADD VALUE IF NOT EXISTS 'PTG';
ALTER TYPE resource_type ADD VALUE IF NOT EXISTS 'PRF';
