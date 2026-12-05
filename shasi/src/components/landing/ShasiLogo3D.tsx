import { useEffect, useMemo, useRef } from "react";
import { useFrame, useThree } from "@react-three/fiber";
import * as THREE from "three";

export type ShasiLogoPreset = "brand" | "royal" | "crystal";

function createSLetterCurve(offsetX: number, offsetY: number, baseZ: number, zWave: number) {
  const pts = [
    new THREE.Vector3(offsetX + 0.56, offsetY + 0.88, baseZ - 0.04),
    new THREE.Vector3(offsetX + 0.22, offsetY + 1.12, baseZ + 0.03),
    new THREE.Vector3(offsetX - 0.34, offsetY + 1.06, baseZ + 0.08),
    new THREE.Vector3(offsetX - 0.56, offsetY + 0.68, baseZ + 0.06),
    new THREE.Vector3(offsetX - 0.42, offsetY + 0.25, baseZ - 0.02),
    new THREE.Vector3(offsetX + 0.02, offsetY + 0.0, baseZ + zWave),
    new THREE.Vector3(offsetX + 0.46, offsetY - 0.26, baseZ + 0.04),
    new THREE.Vector3(offsetX + 0.58, offsetY - 0.68, baseZ - 0.03),
    new THREE.Vector3(offsetX + 0.32, offsetY - 1.06, baseZ - 0.08),
    new THREE.Vector3(offsetX - 0.26, offsetY - 1.12, baseZ - 0.04),
    new THREE.Vector3(offsetX - 0.58, offsetY - 0.86, baseZ + 0.02),
  ];
  return new THREE.CatmullRomCurve3(pts, false, "centripetal", 0.45);
}

function createRibbonGeometry(curve: THREE.CatmullRomCurve3, segments = 140, width = 0.155, depth = 0.115) {
  const frames = curve.computeFrenetFrames(segments, false);
  const positions: number[] = [];
  const normals: number[] = [];
  const indices: number[] = [];
  const hw = width * 0.5;
  const hd = depth * 0.5;
  const worldZ = new THREE.Vector3(0, 0, 1);

  for (let i = 0; i <= segments; i++) {
    const u = i / segments;
    const pt = curve.getPointAt(u);
    const tangent = frames.tangents[i].clone().normalize();
    const side = new THREE.Vector3().crossVectors(worldZ, tangent).normalize();
    const front = new THREE.Vector3().crossVectors(tangent, side).normalize();

    const endTaper = Math.sin(Math.min(1, Math.max(0.08, u)) * Math.PI);
    const wScale = 0.72 + 0.28 * Math.pow(endTaper, 0.35);

    const c0 = pt.clone().addScaledVector(side, -hw * wScale).addScaledVector(front, hd);
    const c1 = pt.clone().addScaledVector(side, hw * wScale).addScaledVector(front, hd);
    const c2 = pt.clone().addScaledVector(side, hw * wScale).addScaledVector(front, -hd);
    const c3 = pt.clone().addScaledVector(side, -hw * wScale).addScaledVector(front, -hd);

    positions.push(c0.x, c0.y, c0.z, c1.x, c1.y, c1.z, c2.x, c2.y, c2.z, c3.x, c3.y, c3.z);
    normals.push(
      front.x, front.y, front.z,
      front.x, front.y, front.z,
      -front.x, -front.y, -front.z,
      -front.x, -front.y, -front.z
    );
  }

  for (let i = 0; i < segments; i++) {
    const a = i * 4;
    const b = (i + 1) * 4;
    indices.push(a, a + 1, b + 1, a, b + 1, b);
    indices.push(a + 1, a + 2, b + 2, a + 1, b + 2, b + 1);
    indices.push(a + 2, a + 3, b + 3, a + 2, b + 3, b + 2);
    indices.push(a + 3, a, b, a + 3, b, b + 3);
  }
  indices.push(0, 3, 2, 0, 2, 1);
  const last = segments * 4;
  indices.push(last, last + 1, last + 2, last, last + 2, last + 3);

  const geom = new THREE.BufferGeometry();
  geom.setAttribute("position", new THREE.Float32BufferAttribute(positions, 3));
  geom.setAttribute("normal", new THREE.Float32BufferAttribute(normals, 3));
  geom.setIndex(indices);
  geom.computeVertexNormals();
  return geom;
}

function createGinkgoGeometries() {
  const stemCurve = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-0.36, -1.32, -0.22),
    new THREE.Vector3(-0.18, -0.68, -0.2),
    new THREE.Vector3(0.05, -0.05, -0.18),
    new THREE.Vector3(0.32, 0.42, -0.16),
  ]);
  const stemGeo = new THREE.TubeGeometry(stemCurve, 48, 0.026, 12, false);

  const leafShape = new THREE.Shape();
  leafShape.moveTo(0.3, 0.38);
  leafShape.bezierCurveTo(-0.08, 0.72, -0.22, 1.32, 0.14, 1.66);
  leafShape.bezierCurveTo(0.34, 1.84, 0.64, 1.82, 0.86, 1.68);
  leafShape.bezierCurveTo(0.95, 1.62, 0.98, 1.44, 0.92, 1.36);
  leafShape.bezierCurveTo(1.04, 1.44, 1.24, 1.48, 1.42, 1.38);
  leafShape.bezierCurveTo(1.68, 1.22, 1.72, 0.82, 1.48, 0.56);
  leafShape.bezierCurveTo(1.24, 0.32, 0.72, 0.3, 0.3, 0.38);

  const leafGeo = new THREE.ExtrudeGeometry(leafShape, {
    steps: 2,
    depth: 0.035,
    bevelEnabled: true,
    bevelThickness: 0.015,
    bevelSize: 0.015,
    bevelSegments: 4,
    curveSegments: 36,
  });

  const posAttr = leafGeo.attributes.position;
  for (let i = 0; i < posAttr.count; i++) {
    const vx = posAttr.getX(i);
    const vy = posAttr.getY(i);
    const vz = posAttr.getZ(i);
    const dx = vx - 0.3;
    const dy = vy - 0.38;
    const dist = Math.sqrt(dx * dx + dy * dy);
    const angle = Math.atan2(dy, dx);
    const ripple = Math.sin(angle * 7.0) * 0.035 * Math.min(1, dist);
    const arch = -0.14 * dist * dist;
    posAttr.setZ(i, vz - 0.17 + ripple + arch);
  }
  leafGeo.computeVertexNormals();

  const spacedPts = leafShape.getSpacedPoints(90);
  const rimPts3D = spacedPts.map((p) => {
    const dx = p.x - 0.3;
    const dy = p.y - 0.38;
    const dist = Math.sqrt(dx * dx + dy * dy);
    const angle = Math.atan2(dy, dx);
    const ripple = Math.sin(angle * 7.0) * 0.035 * Math.min(1, dist);
    const arch = -0.14 * dist * dist;
    return new THREE.Vector3(p.x, p.y, -0.155 + ripple + arch);
  });
  const rimGeo = new THREE.TubeGeometry(new THREE.CatmullRomCurve3(rimPts3D, true), 120, 0.018, 8, true);

  const veinTargets = [
    [0.06, 1.32],
    [0.26, 1.62],
    [0.54, 1.68],
    [0.8, 1.54],
    [1.12, 1.36],
    [1.38, 1.14],
    [1.36, 0.74],
  ];
  const veinGeos = veinTargets.map(([tx, ty]) => {
    const midX = (0.32 + tx) * 0.5 + (ty - 0.42) * 0.04;
    const midY = (0.42 + ty) * 0.5 - (tx - 0.32) * 0.04;
    const vCurve = new THREE.CatmullRomCurve3([
      new THREE.Vector3(0.32, 0.42, -0.13),
      new THREE.Vector3(midX, midY, -0.14),
      new THREE.Vector3(tx, ty, -0.22),
    ]);
    return new THREE.TubeGeometry(vCurve, 24, 0.008, 6, false);
  });

  return { stemGeo, leafGeo, rimGeo, veinGeos };
}

interface ShasiLogo3DProps {
  mode: ShasiLogoPreset;
  scrollProgress: () => number;
  dragRotationRef: React.MutableRefObject<{ yaw: number; pitch: number }>;
  showEmblem?: boolean;
  onEmblemClick?: () => void;
  onEmblemHoverChange?: (hovered: boolean) => void;
}

export function ShasiLogo3D({
  mode,
  scrollProgress,
  dragRotationRef,
  showEmblem = true,
  onEmblemClick,
  onEmblemHoverChange,
}: ShasiLogo3DProps) {
  const heroGroupRef = useRef<THREE.Group>(null);
  const logoGroupRef = useRef<THREE.Group>(null);
  const haloRef = useRef<THREE.Mesh>(null);
  const particlesRef = useRef<THREE.Points>(null);
  const smoothMouseRef = useRef({ x: 0, y: 0 });
  const { size } = useThree();

  const geometries = useMemo(() => {
    const s1 = createRibbonGeometry(createSLetterCurve(-0.22, 0.14, 0.08, 0.12));
    const s2 = createRibbonGeometry(createSLetterCurve(0.06, -0.26, 0.04, -0.12));
    const ginkgo = createGinkgoGeometries();
    const halo = new THREE.TorusGeometry(2.05, 0.012, 16, 120);

    const particleCount = 150;
    const positions = new Float32Array(particleCount * 3);
    for (let i = 0; i < particleCount; i++) {
      positions[i * 3] = (Math.random() - 0.5) * 11;
      positions[i * 3 + 1] = (Math.random() - 0.5) * 8;
      positions[i * 3 + 2] = (Math.random() - 0.5) * 7;
    }
    const particleGeo = new THREE.BufferGeometry();
    particleGeo.setAttribute("position", new THREE.BufferAttribute(positions, 3));

    return { s1, s2, ...ginkgo, halo, particleGeo };
  }, []);

  useEffect(() => {
    return () => {
      geometries.s1.dispose();
      geometries.s2.dispose();
      geometries.stemGeo.dispose();
      geometries.leafGeo.dispose();
      geometries.rimGeo.dispose();
      geometries.veinGeos.forEach((g) => g.dispose());
      geometries.halo.dispose();
      geometries.particleGeo.dispose();
    };
  }, [geometries]);

  const palette = useMemo(() => {
    if (mode === "royal") {
      return {
        s1Color: "#E5C158",
        s2Color: "#D4AF37",
        sEmissive: "#4A3308",
        sMetalness: 0.92,
        sRoughness: 0.16,
        leafColor: "#F0D994",
        leafEmissive: "#5E440C",
        leafEmissiveIntensity: 0.3,
        leafMetalness: 0.85,
        leafRoughness: 0.2,
      };
    }
    if (mode === "crystal") {
      return {
        s1Color: "#F3D098",
        s2Color: "#E6B87D",
        sEmissive: "#69121D",
        sMetalness: 0.85,
        sRoughness: 0.15,
        leafColor: "#FFF3DB",
        leafEmissive: "#881B28",
        leafEmissiveIntensity: 0.42,
        leafMetalness: 0.35,
        leafRoughness: 0.14,
      };
    }
    return {
      s1Color: "#8C5828",
      s2Color: "#9E6733",
      sEmissive: "#381D08",
      sMetalness: 0.78,
      sRoughness: 0.25,
      leafColor: "#FDF6E2",
      leafEmissive: "#523E12",
      leafEmissiveIntensity: 0.22,
      leafMetalness: 0.15,
      leafRoughness: 0.24,
    };
  }, [mode]);

  const isDesktop = size.width >= 1024;

  useFrame((state) => {
    const elapsed = state.clock.getElapsedTime();
    const scrollRatio = Math.max(0, Math.min(1, scrollProgress()));

    smoothMouseRef.current.x += (state.pointer.x - smoothMouseRef.current.x) * 0.06;
    smoothMouseRef.current.y += (state.pointer.y - smoothMouseRef.current.y) * 0.06;

    if (heroGroupRef.current) {
      const gentleSway = Math.sin(elapsed * 0.85) * 0.32;
      heroGroupRef.current.rotation.y =
        gentleSway +
        dragRotationRef.current.yaw +
        smoothMouseRef.current.x * 0.45 +
        scrollRatio * Math.PI * 1.4;
      heroGroupRef.current.rotation.x =
        Math.cos(elapsed * 0.65) * 0.08 +
        dragRotationRef.current.pitch +
        smoothMouseRef.current.y * 0.25 +
        scrollRatio * 0.35;

      const scaleFactor = 1 - scrollRatio * 0.22;
      heroGroupRef.current.scale.setScalar(scaleFactor);
    }

    if (logoGroupRef.current) {
      logoGroupRef.current.position.y = -0.15 + Math.sin(elapsed * 1.4) * 0.06;
    }

    if (haloRef.current) {
      haloRef.current.rotation.z = elapsed * 0.25;
    }

    if (particlesRef.current) {
      particlesRef.current.rotation.y = elapsed * 0.04 + smoothMouseRef.current.x * 0.15;
      particlesRef.current.position.y = Math.sin(elapsed * 0.5) * 0.16;
    }
  });

  return (
    <>
      <points ref={particlesRef} geometry={geometries.particleGeo}>
        <pointsMaterial color="#E5C158" size={0.042} transparent opacity={0.72} />
      </points>

      <group
        ref={heroGroupRef}
        position={[isDesktop ? 1.85 : 0, isDesktop ? 0.12 : -0.4, 0]}
        onClick={(e) => {
          if (e.delta > 5) return;
          e.stopPropagation();
          onEmblemClick?.();
        }}
        onPointerOver={(e) => {
          e.stopPropagation();
          onEmblemHoverChange?.(true);
        }}
        onPointerOut={() => {
          onEmblemHoverChange?.(false);
        }}
      >
        {showEmblem && (
          <mesh position={[0, 0, -0.25]}>
            <circleGeometry args={[2.05, 48]} />
            <meshBasicMaterial transparent opacity={0} depthWrite={false} side={THREE.DoubleSide} />
          </mesh>
        )}
        {showEmblem && (
          <group ref={logoGroupRef} position={[-0.22, -0.15, 0]} scale={[1.18, 1.18, 1.18]}>
            <mesh geometry={geometries.s1}>
              <meshStandardMaterial
                color={palette.s1Color}
                emissive={palette.sEmissive}
                emissiveIntensity={0.25}
                metalness={palette.sMetalness}
                roughness={palette.sRoughness}
              />
            </mesh>
            <mesh geometry={geometries.s2}>
              <meshStandardMaterial
                color={palette.s2Color}
                emissive={palette.sEmissive}
                emissiveIntensity={0.25}
                metalness={palette.sMetalness}
                roughness={palette.sRoughness}
              />
            </mesh>
            <mesh geometry={geometries.stemGeo}>
              <meshStandardMaterial
                color="#D4AF37"
                metalness={0.85}
                roughness={0.22}
                emissive="#3D2B05"
                emissiveIntensity={0.25}
              />
            </mesh>
            <mesh geometry={geometries.leafGeo}>
              <meshPhysicalMaterial
                color={palette.leafColor}
                emissive={palette.leafEmissive}
                emissiveIntensity={palette.leafEmissiveIntensity}
                metalness={palette.leafMetalness}
                roughness={palette.leafRoughness}
                clearcoat={0.8}
                clearcoatRoughness={0.15}
                side={THREE.DoubleSide}
              />
            </mesh>
            <mesh geometry={geometries.rimGeo}>
              <meshStandardMaterial
                color="#D4AF37"
                metalness={0.85}
                roughness={0.22}
                emissive="#3D2B05"
                emissiveIntensity={0.25}
              />
            </mesh>
            {geometries.veinGeos.map((geo, idx) => (
              <mesh key={idx} geometry={geo}>
                <meshStandardMaterial
                  color="#D4AF37"
                  metalness={0.85}
                  roughness={0.22}
                  emissive="#3D2B05"
                  emissiveIntensity={0.25}
                />
              </mesh>
            ))}
          </group>
        )}

        <mesh ref={haloRef} geometry={geometries.halo} rotation={[0.25, -0.2, 0]}>
          <meshStandardMaterial
            color="#E5C158"
            metalness={0.9}
            roughness={0.2}
            transparent
            opacity={0.55}
          />
        </mesh>
      </group>
    </>
  );
}
