const API_BASE = '/api';

const VALID_STYLES = ['欧式', '美式', '日式', '中式', '混合'];
const VALID_LEATHER = ['植鞣革', '铬鞣革', '混合革'];
const VALID_CRAFTS = ['雕刻', '染色', '编织', '烫金', '混合'];
const VALID_DIFFICULTY = ['初级', '中级', '高级', '大师级'];

let currentUser = null;
let creators = [];
let artworks = [];

document.addEventListener('DOMContentLoaded', () => {
    loadCreators();
    loadArtworks();
    updateUserSelect();
    
    document.getElementById('registerForm').addEventListener('submit', handleRegister);
    document.getElementById('publishForm').addEventListener('submit', handlePublish);
});

function showPage(pageName) {
    document.querySelectorAll('.page').forEach(p => p.style.display = 'none');
    document.getElementById(pageName + 'Page').style.display = 'block';
    
    if (pageName === 'home') loadArtworks();
    if (pageName === 'creators') loadCreators();
    if (pageName === 'favorites') loadFavorites();
}

async function loadCreators() {
    try {
        const res = await fetch(API_BASE + '/creators');
        const data = await res.json();
        if (data.success) {
            creators = data.data;
            renderCreators(creators);
            updateUserSelect();
        }
    } catch (e) {
        console.error('Failed to load creators:', e);
    }
}

async function loadArtworks() {
    try {
        const res = await fetch(API_BASE + '/artworks');
        const data = await res.json();
        if (data.success) {
            artworks = data.data;
            renderArtworks(artworks, 'artworksList');
        }
    } catch (e) {
        console.error('Failed to load artworks:', e);
    }
}

function renderCreators(creatorList) {
    const container = document.getElementById('creatorsList');
    if (creatorList.length === 0) {
        container.innerHTML = '<div class="empty-state"><p>还没有创作者</p><p>快来注册成为第一个创作者吧！</p></div>';
        return;
    }
    
    container.innerHTML = creatorList.map(c => `
        <div class="creator-card" onclick="showCreatorDetail(${c.id})">
            <div class="creator-avatar">${c.nickname.charAt(0)}</div>
            <h3>${c.nickname}</h3>
            <p>风格: ${c.style}</p>
            <div class="creator-stats" id="creator-stats-${c.id}">
                <span>加载中...</span>
            </div>
        </div>
    `).join('');
    
    creatorList.forEach(c => loadCreatorStats(c.id));
}

async function loadCreatorStats(creatorId) {
    try {
        const res = await fetch(`${API_BASE}/creators/${creatorId}/stats`);
        const data = await res.json();
        if (data.success) {
            const stats = data.data;
            const container = document.getElementById(`creator-stats-${creatorId}`);
            if (container) {
                container.innerHTML = `
                    <span>作品: ${stats.artwork_count}</span>
                    <span>评分: ${stats.avg_overall.toFixed(1)}</span>
                `;
            }
        }
    } catch (e) {
        console.error('Failed to load stats:', e);
    }
}

function renderArtworks(artworkList, containerId) {
    const container = document.getElementById(containerId);
    if (artworkList.length === 0) {
        container.innerHTML = '<div class="empty-state"><p>还没有作品</p><p>快来发布第一个作品吧！</p></div>';
        return;
    }
    
    container.innerHTML = artworkList.map(a => {
        const isFavorite = checkFavorite(a.id);
        return `
            <div class="artwork-card" onclick="showArtworkDetail(${a.id})">
                <img src="${a.image_url}" alt="${a.title}" onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 300 200%22><rect fill=%22%23DEB887%22 width=%22300%22 height=%22200%22/><text x=%22150%22 y=%22100%22 text-anchor=%22middle%22 fill=%22%238B4513%22 font-size=%2220%22>皮雕作品</text></svg>'">
                <div class="artwork-info">
                    <h3>${a.title}</h3>
                    <div class="artwork-tags">
                        <span class="tag">${a.leather_type}</span>
                        <span class="tag">${a.craft}</span>
                        <span class="tag">${a.difficulty}</span>
                    </div>
                    <div class="artwork-meta">
                        <span>创作者: ${a.creator_nickname || '未知'}</span>
                        <button class="favorite-btn ${isFavorite ? 'active' : ''}" onclick="event.stopPropagation(); toggleFavorite(${a.id})">
                            ${isFavorite ? '❤️' : '🤍'}
                        </button>
                    </div>
                </div>
            </div>
        `;
    }).join('');
}

async function showCreatorDetail(creatorId) {
    const creator = creators.find(c => c.id === creatorId);
    if (!creator) return;
    
    const statsRes = await fetch(`${API_BASE}/creators/${creatorId}/stats`);
    const statsData = await statsRes.json();
    const stats = statsData.data;
    
    const artworksRes = await fetch(`${API_BASE}/creators/${creatorId}/artworks`);
    const artworksData = await artworksRes.json();
    const creatorArtworks = artworksData.data;
    
    document.querySelectorAll('.page').forEach(p => p.style.display = 'none');
    document.getElementById('creatorDetailPage').style.display = 'block';
    
    document.getElementById('creatorDetail').innerHTML = `
        <div class="creator-detail-header">
            <div class="creator-detail-avatar">${creator.nickname.charAt(0)}</div>
            <div class="creator-detail-info">
                <h2>${creator.nickname}</h2>
                <p style="color: #666; margin-bottom: 10px;">风格: ${creator.style}</p>
                <div class="creator-detail-stats">
                    <div class="stat-item">
                        <div class="stat-value">${stats.artwork_count}</div>
                        <div class="stat-label">作品数量</div>
                    </div>
                    <div class="stat-item">
                        <div class="stat-value">${stats.avg_quality.toFixed(1)}</div>
                        <div class="stat-label">平均质量</div>
                    </div>
                    <div class="stat-item">
                        <div class="stat-value">${stats.avg_creativity.toFixed(1)}</div>
                        <div class="stat-label">平均创意</div>
                    </div>
                    <div class="stat-item">
                        <div class="stat-value">${stats.avg_practical.toFixed(1)}</div>
                        <div class="stat-label">平均实用</div>
                    </div>
                    <div class="stat-item">
                        <div class="stat-value">${stats.avg_overall.toFixed(1)}</div>
                        <div class="stat-label">综合评分</div>
                    </div>
                </div>
            </div>
        </div>
        <h3 style="color: #8B4513; margin-bottom: 20px;">作品列表</h3>
        <div class="artworks-grid" id="creatorArtworksList"></div>
    `;
    
    renderArtworks(creatorArtworks, 'creatorArtworksList');
}

async function showArtworkDetail(artworkId) {
    const artwork = artworks.find(a => a.id === artworkId);
    if (!artwork) return;
    
    const reviewsRes = await fetch(`${API_BASE}/artworks/${artworkId}/reviews`);
    const reviewsData = await reviewsRes.json();
    const reviews = reviewsData.data;
    
    let hasReviewed = false;
    if (currentUser) {
        const checkRes = await fetch(`${API_BASE}/reviews/check?artwork_id=${artworkId}&reviewer_nickname=${encodeURIComponent(currentUser.nickname)}`);
        const checkData = await checkRes.json();
        hasReviewed = checkData.data.has_reviewed;
    }
    
    const canReview = currentUser && !hasReviewed && artwork.creator_nickname !== currentUser.nickname;
    
    document.querySelectorAll('.page').forEach(p => p.style.display = 'none');
    document.getElementById('detailPage').style.display = 'block';
    
    const avgQuality = reviews.length > 0 ? reviews.reduce((s, r) => s + r.quality, 0) / reviews.length : 0;
    const avgCreativity = reviews.length > 0 ? reviews.reduce((s, r) => s + r.creativity, 0) / reviews.length : 0;
    const avgPractical = reviews.length > 0 ? reviews.reduce((s, r) => s + r.practical, 0) / reviews.length : 0;
    
    document.getElementById('artworkDetail').innerHTML = `
        <div class="artwork-detail">
            <img src="${artwork.image_url}" alt="${artwork.title}" onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 400 300%22><rect fill=%22%23DEB887%22 width=%22400%22 height=%22300%22/><text x=%22200%22 y=%22150%22 text-anchor=%22middle%22 fill=%22%238B4513%22 font-size=%2224%22>皮雕作品</text></svg>'">
            <div class="artwork-detail-info">
                <h2>${artwork.title}</h2>
                <div class="tags">
                    <span class="tag">${artwork.leather_type}</span>
                    <span class="tag">${artwork.craft}</span>
                    <span class="tag">${artwork.difficulty}</span>
                </div>
                <p style="margin-bottom: 15px; color: #666;">
                    <strong>创作者:</strong> 
                    <span style="color: #D2691E; cursor: pointer; text-decoration: underline;" onclick="showCreatorDetail(${artwork.creator_id})">${artwork.creator_nickname || '未知'}</span>
                </p>
                <p style="margin-bottom: 15px; color: #666;"><strong>发布时间:</strong> ${artwork.created_at}</p>
                ${reviews.length > 0 ? `
                    <div style="background: #FFF8DC; padding: 15px; border-radius: 8px; margin-bottom: 15px;">
                        <h4 style="color: #8B4513; margin-bottom: 10px;">平均评分</h4>
                        <div style="display: flex; gap: 20px; font-size: 14px;">
                            <span>质量: ⭐${avgQuality.toFixed(1)}</span>
                            <span>创意: ⭐${avgCreativity.toFixed(1)}</span>
                            <span>实用: ⭐${avgPractical.toFixed(1)}</span>
                        </div>
                    </div>
                ` : ''}
            </div>
            
            <div class="review-section">
                ${canReview ? `
                    <div class="review-form">
                        <h3>发表评论</h3>
                        <div class="rating-group">
                            <label>质量:</label>
                            <div class="stars" id="quality-stars">
                                ${[1,2,3,4,5].map(i => `<span class="star" data-value="${i}" onclick="setRating('quality', ${i})">★</span>`).join('')}
                            </div>
                        </div>
                        <div class="rating-group">
                            <label>创意:</label>
                            <div class="stars" id="creativity-stars">
                                ${[1,2,3,4,5].map(i => `<span class="star" data-value="${i}" onclick="setRating('creativity', ${i})">★</span>`).join('')}
                            </div>
                        </div>
                        <div class="rating-group">
                            <label>实用:</label>
                            <div class="stars" id="practical-stars">
                                ${[1,2,3,4,5].map(i => `<span class="star" data-value="${i}" onclick="setRating('practical', ${i})">★</span>`).join('')}
                            </div>
                        </div>
                        <div class="form-group">
                            <label>评论内容:</label>
                            <textarea id="review-comment" rows="4" style="width: 100%; padding: 10px; border: 2px solid #DEB887; border-radius: 8px; resize: vertical;"></textarea>
                        </div>
                        <button onclick="submitReview(${artworkId})" style="background: #D2691E; color: white; border: none; padding: 12px 30px; border-radius: 8px; cursor: pointer; font-size: 16px;">提交评论</button>
                    </div>
                ` : !currentUser ? `
                    <div class="review-form" style="text-align: center; color: #666;">
                        <p>请先选择身份后再发表评论</p>
                    </div>
                ` : hasReviewed ? `
                    <div class="review-form" style="text-align: center; color: #666;">
                        <p>您已评论过此作品</p>
                    </div>
                ` : artwork.creator_nickname === currentUser.nickname ? `
                    <div class="review-form" style="text-align: center; color: #666;">
                        <p>不能评论自己的作品</p>
                    </div>
                ` : ''}
                
                <h3 style="color: #8B4513; margin-bottom: 20px;">评论列表 (${reviews.length})</h3>
                <div class="review-list">
                    ${reviews.length === 0 ? `
                        <div class="empty-state" style="padding: 30px;">
                            <p>暂无评论，快来抢沙发！</p>
                        </div>
                    ` : reviews.map(r => {
                        return `
                            <div class="review-item">
                                <div class="review-header">
                                    <strong style="color: #8B4513;">${r.reviewer_nickname || '匿名'}</strong>
                                    <span style="color: #888; font-size: 12px;">${r.created_at}</span>
                                </div>
                                <div class="review-rating">
                                    <span>质量: ⭐${r.quality}</span>
                                    <span>创意: ⭐${r.creativity}</span>
                                    <span>实用: ⭐${r.practical}</span>
                                </div>
                                <p class="review-comment" style="margin-top: 10px;">${r.comment || '（无文字评论）'}</p>
                            </div>
                        `;
                    }).join('')}
                </div>
            </div>
        </div>
    `;
    
    window.currentRating = { quality: 0, creativity: 0, practical: 0 };
}

function setRating(type, value) {
    window.currentRating[type] = value;
    document.querySelectorAll(`#${type}-stars .star`).forEach((star, idx) => {
        star.classList.toggle('active', idx < value);
    });
}

async function submitReview(artworkId) {
    if (!currentUser) {
        alert('请先选择身份');
        return;
    }
    
    const { quality, creativity, practical } = window.currentRating;
    if (quality === 0 || creativity === 0 || practical === 0) {
        alert('请完成所有评分');
        return;
    }
    
    const comment = document.getElementById('review-comment').value;
    
    try {
        const res = await fetch(`${API_BASE}/artworks/${artworkId}/reviews`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                artwork_id: artworkId,
                reviewer_id: currentUser.id,
                reviewer_nickname: currentUser.nickname,
                quality,
                creativity,
                practical,
                comment
            })
        });
        
        const data = await res.json();
        if (data.success) {
            alert('评论成功！');
            showArtworkDetail(artworkId);
        } else {
            alert(data.error || '评论失败');
        }
    } catch (e) {
        alert('评论失败: ' + e.message);
    }
}

function updateUserSelect() {
    const select = document.getElementById('userSelect');
    select.innerHTML = '<option value="">选择身份</option>' +
        creators.map(c => `<option value="${c.id}">${c.nickname}</option>`).join('');
    
    if (currentUser) {
        select.value = currentUser.id;
    }
}

function switchUser(userId) {
    if (!userId) {
        currentUser = null;
        document.getElementById('currentUser').textContent = '未登录';
    } else {
        currentUser = creators.find(c => c.id === parseInt(userId));
        document.getElementById('currentUser').textContent = '当前: ' + currentUser.nickname;
    }
}

async function handleRegister(e) {
    e.preventDefault();
    
    const nickname = document.getElementById('regNickname').value.trim();
    const style = document.getElementById('regStyle').value;
    
    if (!nickname) {
        alert('昵称不能为空');
        return;
    }
    
    if (!VALID_STYLES.includes(style)) {
        alert('风格必须是以下之一: ' + VALID_STYLES.join(', '));
        return;
    }
    
    try {
        const res = await fetch(API_BASE + '/creators', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ nickname, style })
        });
        
        const data = await res.json();
        if (data.success) {
            alert('注册成功！');
            document.getElementById('registerForm').reset();
            loadCreators();
            showPage('home');
        } else {
            alert(data.error || '注册失败');
        }
    } catch (e) {
        alert('注册失败: ' + e.message);
    }
}

async function handlePublish(e) {
    e.preventDefault();
    
    if (!currentUser) {
        alert('请先选择身份或注册成为创作者');
        return;
    }
    
    const title = document.getElementById('artTitle').value.trim();
    const leatherType = document.getElementById('artLeather').value;
    const craft = document.getElementById('artCraft').value;
    const imageURL = document.getElementById('artImage').value.trim();
    const difficulty = document.getElementById('artDifficulty').value;
    
    if (!title) {
        alert('作品标题不能为空');
        return;
    }
    
    if (!imageURL) {
        alert('图片URL不能为空');
        return;
    }
    
    if (!VALID_LEATHER.includes(leatherType)) {
        alert('皮革类型必须是以下之一: ' + VALID_LEATHER.join(', '));
        return;
    }
    
    if (!VALID_CRAFTS.includes(craft)) {
        alert('工艺必须是以下之一: ' + VALID_CRAFTS.join(', '));
        return;
    }
    
    if (!VALID_DIFFICULTY.includes(difficulty)) {
        alert('难度必须是以下之一: ' + VALID_DIFFICULTY.join(', '));
        return;
    }
    
    const artwork = {
        creator_id: currentUser.id,
        title,
        leather_type: leatherType,
        craft,
        image_url: imageURL,
        difficulty
    };
    
    try {
        const res = await fetch(API_BASE + '/artworks', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(artwork)
        });
        
        const data = await res.json();
        if (data.success) {
            alert('发布成功！');
            document.getElementById('publishForm').reset();
            loadArtworks();
            showPage('home');
        } else {
            alert(data.error || '发布失败');
        }
    } catch (e) {
        alert('发布失败: ' + e.message);
    }
}

function getFavorites() {
    try {
        return JSON.parse(localStorage.getItem('leathercraft_favorites') || '[]');
    } catch {
        return [];
    }
}

function saveFavorites(favs) {
    localStorage.setItem('leathercraft_favorites', JSON.stringify(favs));
}

function checkFavorite(artworkId) {
    return getFavorites().includes(artworkId);
}

function toggleFavorite(artworkId) {
    let favs = getFavorites();
    if (favs.includes(artworkId)) {
        favs = favs.filter(id => id !== artworkId);
    } else {
        favs.push(artworkId);
    }
    saveFavorites(favs);
    loadArtworks();
}

function loadFavorites() {
    const favIds = getFavorites();
    const favArtworks = artworks.filter(a => favIds.includes(a.id));
    renderArtworks(favArtworks, 'favoritesList');
}
