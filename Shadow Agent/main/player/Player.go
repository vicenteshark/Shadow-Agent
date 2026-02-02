components {
  id: "Player"
  component: "/main/player/Player.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"Player Top Down\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/main/assets/Atlas.atlas\"\n"
  "}\n"
  ""
  scale {
    x: 5.0
    y: 5.0
  }
}
embedded_components {
  id: "collisionobject"
  type: "collisionobject"
  data: "type: COLLISION_OBJECT_TYPE_KINEMATIC\n"
  "mass: 0.0\n"
  "friction: 0.1\n"
  "restitution: 0.5\n"
  "group: \"player\"\n"
  "mask: \"wall\"\n"
  "mask: \"item\"\n"
  "mask: \"exit\"\n"
  "mask: \"enemy\"\n"
  "embedded_collision_shape {\n"
  "  shapes {\n"
  "    shape_type: TYPE_BOX\n"
  "    position {\n"
  "      x: 1.0\n"
  "      y: 7.0\n"
  "    }\n"
  "    rotation {\n"
  "    }\n"
  "    index: 0\n"
  "    count: 3\n"
  "  }\n"
  "  data: 60.63343\n"
  "  data: 57.449867\n"
  "  data: 10.0\n"
  "}\n"
  ""
}
