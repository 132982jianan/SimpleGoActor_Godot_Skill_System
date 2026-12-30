package engine

import (
	"math"
	"strconv"
	"strings"

	"simplegoactor/server/common/xls"
)

/*
障碍墙体矩形（阻挡移动、投射物与冲锋/击退射线）
*/
type WallRect struct {
	X float32 //左上角 X
	Y float32 //左上角 Y
	W float32 //宽度
	H float32 //高度
}

/*
地图传送阵定义（支持本服同节点与本服<->跨服节点无缝传送）
*/
type MapPortal struct {
	ID          int32   //传送阵 ID
	X           float32 //中心 X
	Y           float32 //中心 Y
	TargetMapID int32   //目标地图模板 ID
	TargetX     float32 //传送目标落点 X
	TargetY     float32 //传送目标落点 Y
	Label       string  //提示名称
}

/*
野怪刷新点定义
*/
type MonsterSpawner struct {
	MonsterID  int32   //MonsterConfig ID
	X          float32 //中心 X
	Y          float32 //中心 Y
	Count      int32   //数量
	RespawnSec int32   //死亡后刷新秒数
}

/*
地图二维碰撞网格与射线防穿墙计算器（从 Luban MapConfig 解析构建）
*/
type MapGrid struct {
	Width    float32          //地图宽度（像素）
	Height   float32          //地图高度（像素）
	Walls    []WallRect       //障碍墙体列表
	Portals  []MapPortal      //传送阵列表
	Spawners []MonsterSpawner //野怪刷新点列表
}

/*
功能: NewMapGrid 从 Luban MapConfig 解析地图边界、障碍墙体、传送阵与野怪刷新点
*/
func NewMapGrid(cfg *xls.MapConfig) *MapGrid {
	grid := &MapGrid{
		Width:  float32(cfg.Width),
		Height: float32(cfg.Height),
	}
	if grid.Width <= 0 {
		grid.Width = 1600
	}
	if grid.Height <= 0 {
		grid.Height = 1200
	}

	// 1. 解析障碍墙体 x:y:w:h
	for _, raw := range cfg.Walls {
		parts := strings.Split(strings.TrimSpace(raw), ":")
		if len(parts) < 4 {
			continue
		}
		x, _ := strconv.ParseFloat(parts[0], 32)
		y, _ := strconv.ParseFloat(parts[1], 32)
		w, _ := strconv.ParseFloat(parts[2], 32)
		h, _ := strconv.ParseFloat(parts[3], 32)
		if w > 0 && h > 0 {
			grid.Walls = append(grid.Walls, WallRect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)})
		}
	}

	// 2. 解析传送阵 id:x:y:targetMapId:targetX:targetY:label
	for _, raw := range cfg.Portals {
		parts := strings.Split(strings.TrimSpace(raw), ":")
		if len(parts) < 7 {
			continue
		}
		id, _ := strconv.Atoi(parts[0])
		x, _ := strconv.ParseFloat(parts[1], 32)
		y, _ := strconv.ParseFloat(parts[2], 32)
		toMap, _ := strconv.Atoi(parts[3])
		toX, _ := strconv.ParseFloat(parts[4], 32)
		toY, _ := strconv.ParseFloat(parts[5], 32)
		grid.Portals = append(grid.Portals, MapPortal{
			ID:          int32(id),
			X:           float32(x),
			Y:           float32(y),
			TargetMapID: int32(toMap),
			TargetX:     float32(toX),
			TargetY:     float32(toY),
			Label:       strings.Join(parts[6:], ":"),
		})
	}

	// 3. 解析野怪刷新点 monsterId:x:y:count:respawnSec
	for _, raw := range cfg.MonsterSpawns {
		parts := strings.Split(strings.TrimSpace(raw), ":")
		if len(parts) < 5 {
			continue
		}
		monID, _ := strconv.Atoi(parts[0])
		x, _ := strconv.ParseFloat(parts[1], 32)
		y, _ := strconv.ParseFloat(parts[2], 32)
		cnt, _ := strconv.Atoi(parts[3])
		respawn, _ := strconv.Atoi(parts[4])
		if monID > 0 && cnt > 0 {
			grid.Spawners = append(grid.Spawners, MonsterSpawner{
				MonsterID:  int32(monID),
				X:          float32(x),
				Y:          float32(y),
				Count:      int32(cnt),
				RespawnSec: int32(respawn),
			})
		}
	}
	return grid
}

/*
功能: IsBlocked 检测指定坐标点是否超出地图边界或落入障碍墙体（pad 为实体碰撞边距）
*/
func (g *MapGrid) IsBlocked(x, y, pad float32) bool {
	if x < pad || y < pad || x > g.Width-pad || y > g.Height-pad {
		return true
	}
	for _, w := range g.Walls {
		if x >= w.X-pad && x <= w.X+w.W+pad && y >= w.Y-pad && y <= w.Y+w.H+pad {
			return true
		}
	}
	return false
}

/*
功能: RaycastMove 沿起点到终点以 14px 步进检测防穿墙，返回最终安全落点与是否撞墙标记
*/
func (g *MapGrid) RaycastMove(fromX, fromY, toX, toY, pad float32) (float32, float32, bool) {
	dx := toX - fromX
	dy := toY - fromY
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 0.5 {
		return fromX, fromY, false
	}
	steps := int(math.Ceil(float64(dist) / 14.0))
	if steps < 1 {
		steps = 1
	}
	lastX, lastY := fromX, fromY
	for i := 1; i <= steps; i++ {
		t := float32(i) / float32(steps)
		nx := fromX + dx*t
		ny := fromY + dy*t
		if g.IsBlocked(nx, ny, pad) {
			return lastX, lastY, true
		}
		lastX, lastY = nx, ny
	}
	return lastX, lastY, false
}

/*
功能: FindPortal 按传送阵 ID 查找配置
*/
func (g *MapGrid) FindPortal(portalID int32) *MapPortal {
	for i := range g.Portals {
		if g.Portals[i].ID == portalID {
			return &g.Portals[i]
		}
	}
	return nil
}
