package pers.eastwind.billmanager.attach.service;

import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.core.io.FileSystemResource;
import pers.eastwind.billmanager.attach.model.AttachDTO;
import pers.eastwind.billmanager.attach.util.FileUtil;
import pers.eastwind.billmanager.common.BaseServiceTest;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;

import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * 附件服务边界测试：命名空间、文件名与瞬时附件的访问范围。
 */
class AttachServiceTest extends BaseServiceTest {

    @Autowired
    private AttachService attachService;

    private AttachDTO upload(String namespace, String fileName) throws IOException {
        Path tempFile = Files.createTempFile("attach-", ".txt");
        Files.writeString(tempFile, "attach content");
        Path named = tempFile.resolveSibling(fileName);
        Files.move(tempFile, named);

        List<AttachDTO> uploaded = attachService.upload(namespace, List.of(new FileSystemResource(named)));
        Files.deleteIfExists(named);
        return uploaded.getFirst();
    }

    @Test
    @DisplayName("文件名不能包含路径分隔符或为 ..")
    void shouldRejectInvalidFileName() {
        assertThrows(RuntimeException.class, () -> FileUtil.validName("a/b"));
        assertThrows(RuntimeException.class, () -> FileUtil.validName("a\\b"));
        assertThrows(RuntimeException.class, () -> FileUtil.validName(".."));
    }

    @Test
    @DisplayName("命名空间直接参与存储路径，不能包含分隔符")
    void shouldRejectInvalidNamespace() throws IOException {
        Path tempFile = Files.createTempFile("attach-", ".txt");
        Files.writeString(tempFile, "attach content");

        RuntimeException ex = assertThrows(RuntimeException.class,
                () -> attachService.upload("BAD/NS", List.of(new FileSystemResource(tempFile))));
        assertTrue(ex.getMessage().contains("附件命名空间不合法"));
        Files.deleteIfExists(tempFile);
    }

    @Test
    @DisplayName("未绑定单据的暂存附件只对上传者可见")
    void shouldLimitTransientAttachmentToUploader() throws IOException {
        AttachDTO uploaded = upload("TEST_ATTACH", "私有暂存附件.txt");

        setUser();

        RuntimeException readEx = assertThrows(RuntimeException.class, () -> attachService.getPath(uploaded.getId()));
        assertTrue(readEx.getMessage().contains("无权访问该附件"));

        RuntimeException persistEx = assertThrows(RuntimeException.class,
                () -> attachService.persist(List.of(uploaded.getId())));
        assertTrue(persistEx.getMessage().contains("无权访问该附件"));
    }

    @Test
    @DisplayName("批量提交任一附件不存在时拒绝")
    void shouldRejectPersistUnknownAttachment() throws IOException {
        AttachDTO uploaded = upload("TEST_ATTACH", "批量提交附件.txt");

        RuntimeException ex = assertThrows(RuntimeException.class,
                () -> attachService.persist(List.of(uploaded.getId(), 999999)));
        assertTrue(ex.getMessage().contains("附件不存在"));
    }
}
